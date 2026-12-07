package check

import (
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func init() { registerFileCheck(exitStatusLostCheck) }

// exitStatusLostFd1 says where a command's standard output goes.
type exitStatusLostFd1 int

const (
	exitStatusLostInherit   exitStatusLostFd1 = iota // where the enclosing code's goes
	exitStatusLostStderr                             // to standard error
	exitStatusLostElsewhere                          // a file, /dev/null, a pipe, a capture
)

// exitStatusLostErrorWords say that a message reports a failure.
var exitStatusLostErrorWords = regexp.MustCompile(`(?i)\b(error|fail|abort)\w*|\b(fatal|cannot|can't|could not|couldn't|unable|invalid|missing|not found|denied|refused|unknown|unrecognized|unsupported|not supported|no such|not installed|illegal)\b`)

// exitStatusLostUsage says that a message is a usage: printed on stderr,
// it answers wrong arguments.
var exitStatusLostUsage = regexp.MustCompile(`(?i)\busage\b`)

// exitStatusLostGraceful say that a message is not a failure, even next to
// an error word: "docker not found, skipping".
var exitStatusLostGraceful = regexp.MustCompile(`(?i)\b(warn|skip|ignor)\w*|\b(nothing to|no need|not needed)\b`)

// exitStatusLostSuccess say that a message is not a failure, unless it
// holds an error word too: "done", but "failed to complete".
var exitStatusLostSuccess = regexp.MustCompile(`(?i)\b(done|finished|complete|completed|success|successful|successfully|succeeded|already|up[ -]to[ -]date|info|notice|debug)\b`)

// exitStatusLostNegated are the error words a message denies: "no errors",
// "0 failed", "without error".
var exitStatusLostNegated = regexp.MustCompile(`(?i)\b(no|zero|0|without)\s+(error|fail|abort|missing|invalid|unknown)\w*`)

// exitStatusLostHelpers are the words of the names of the functions that
// end a script on a failure: die, fatal, log::error, print_usage.
var exitStatusLostHelpers = regexp.MustCompile(`(?i)^(die|fatal|fail|failed|failure|error|err|abort|panic|bail|croak|usage)$`)

// exitStatusLostCheck reports an exit or a return that follows a message
// on standard error and reports success. A bare jump returns the status
// of the message, 0: it is reported when something says it is a failure,
// the text of the message, or the path that leads to it (cmd || { …; }, a
// die function). exit 0 or return 0 is reported after a message that says
// it is an error.
//
// Not reported: cmd || exit (the status is cmd's failure); a jump after a
// command that is not a message, or after a message on standard output
// (usage; exit after -h); exit $?, which is ShellCheck's SC2320; a message
// that says it is not a failure (done, skipping); a -h or --help branch of
// a case; a function a trap runs, where a bare exit keeps the script's
// status.
func exitStatusLostCheck(in *inspector) {
	if !in.on("exit-status-lost") {
		return
	}
	st := &exitStatusLostState{in: in, funcs: map[string]*syntax.FuncDecl{}, traps: exitStatusLostTraps(in.tree)}
	defined := map[string]int{}
	for _, fn := range funcDecls(in.tree) {
		if fn.Name != nil {
			defined[fn.Name.Value]++
			st.funcs[fn.Name.Value] = fn
		}
	}
	for name, n := range defined {
		if n > 1 {
			delete(st.funcs, name) // which one runs depends on the call
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		if n == nil {
			st.stack = st.stack[:len(st.stack)-1]
			return true
		}
		st.stack = append(st.stack, n)
		switch c := n.(type) {
		case *syntax.File:
			st.list(c.Stmts)
		case *syntax.Block:
			st.list(c.Stmts)
		case *syntax.Subshell:
			st.list(c.Stmts)
		case *syntax.IfClause:
			st.list(c.Then)
		case *syntax.WhileClause:
			st.list(c.Do)
		case *syntax.ForClause:
			st.list(c.Do)
		case *syntax.CaseItem:
			st.list(c.Stmts)
		case *syntax.CmdSubst:
			st.list(c.Stmts)
		case *syntax.BinaryCmd:
			// message && exit: the exit runs once the message succeeded.
			if c.Op == syntax.AndStmt {
				st.check(c.X, c.Y)
			}
		}
		return true
	})
}

// exitStatusLostState is what the check knows of a file as it walks it.
type exitStatusLostState struct {
	in    *inspector
	funcs map[string]*syntax.FuncDecl // the functions defined once
	traps map[string]bool             // the words of the traps' commands
	stack []syntax.Node               // the nodes from the file down to the current one
}

// list checks each statement of a list against the one before it.
func (st *exitStatusLostState) list(stmts []*syntax.Stmt) {
	for i := 1; i < len(stmts); i++ {
		st.check(stmts[i-1], stmts[i])
	}
}

// check reports jump when it reports success right after the message
// prev.
func (st *exitStatusLostState) check(prev, jump *syntax.Stmt) {
	name, bare, zero := exitStatusLostJump(jump)
	if name == "" || (!bare && !zero) {
		return
	}
	if fn := st.enclosingFunc(); (fn != "" && st.traps[fn]) || st.helpBranch() {
		return
	}
	ok, fd1, words := st.message(prev, 0)
	if !ok || exitStatusLostCombine(fd1, st.inherited()) != exitStatusLostStderr {
		return
	}
	text := strings.Join(words, " ")
	if exitStatusLostGraceful.MatchString(text) {
		return
	}
	failure := exitStatusLostErrorWords.MatchString(exitStatusLostNegated.ReplaceAllString(text, " "))
	pos := jump.Cmd.(*syntax.CallExpr).Args[0].Pos()
	switch {
	case bare && (failure || exitStatusLostUsage.MatchString(text) || (!exitStatusLostSuccess.MatchString(text) && st.failurePath())):
		verb := "exits with"
		if name == "return" {
			verb = "returns"
		}
		st.in.add("exit-status-lost", pos, 1, name+" after an error message "+verb+" the message's status, 0: the failure reports success; "+name+" 1")
	case zero && failure:
		st.in.add("exit-status-lost", pos, 1, name+" 0 after an error message: the failure reports success; "+name+" 1")
	}
}

// failurePath reports whether the code being checked runs on a failure:
// in a function named like die, fatal, error or usage; in the { …; } of
// cmd || { …; }, the then of if ! cmd, or the else of if cmd, where cmd is
// a command and not a test; in the *) branch of a case.
func (st *exitStatusLostState) failurePath() bool {
	if fn := st.enclosingFunc(); fn != "" {
		for _, w := range strings.FieldsFunc(fn, func(r rune) bool { return strings.ContainsRune("_:.-", r) }) {
			if exitStatusLostHelpers.MatchString(w) {
				return true
			}
		}
	}
	// The list holding the jump: past message && jump.
	i := len(st.stack) - 1
	for i >= 0 {
		if b, ok := st.stack[i].(*syntax.BinaryCmd); ok && b.Op == syntax.AndStmt {
			i--
		} else if _, ok := st.stack[i].(*syntax.Stmt); ok {
			i--
		} else {
			break
		}
	}
	if i < 0 {
		return false
	}
	switch c := st.stack[i].(type) {
	case *syntax.Block, *syntax.Subshell:
		if i >= 2 {
			or, ok := st.stack[i-2].(*syntax.BinaryCmd)
			return ok && or.Op == syntax.OrStmt && st.stack[i-1] == or.Y && !or.X.Negated && exitStatusLostCommand(or.X)
		}
	case *syntax.IfClause:
		if len(c.Cond) == 1 {
			return c.Cond[0].Negated && exitStatusLostCommand(c.Cond[0])
		}
		if parent, ok := st.stack[i-1].(*syntax.IfClause); ok && len(c.Cond) == 0 && len(parent.Cond) == 1 {
			return !parent.Cond[0].Negated && exitStatusLostCommand(parent.Cond[0])
		}
	case *syntax.CaseItem:
		for _, p := range c.Patterns {
			if v, _ := static(p); v == "*" {
				return true
			}
		}
	}
	return false
}

// exitStatusLostCommand reports whether the status of a statement is that
// of a command, whose failure is an error, rather than of a test ([[ ]],
// [ ], test, (( ))), whose failure is an answer.
func exitStatusLostCommand(s *syntax.Stmt) bool {
	switch c := s.Cmd.(type) {
	case *syntax.TestClause, *syntax.ArithmCmd, *syntax.LetClause:
		return false
	case *syntax.BinaryCmd:
		if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
			return exitStatusLostCommand(c.Y) // the last one that ran
		}
	case *syntax.CallExpr:
		if len(c.Args) > 0 {
			switch name, _ := static(c.Args[0]); name {
			case "[", "test", "true", "false", ":":
				return false
			}
		}
	}
	return true
}

// exitStatusLostJump tells whether a statement is an exit or a return, and
// whether it has no status (bare) or the status 0 (zero).
func exitStatusLostJump(s *syntax.Stmt) (name string, bare, zero bool) {
	if s == nil || s.Negated || s.Background || s.Coprocess {
		return "", false, false
	}
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) == 0 || len(c.Args) > 2 {
		return "", false, false
	}
	name, _ = static(c.Args[0])
	if name != "exit" && name != "return" {
		return "", false, false
	}
	if len(c.Args) == 1 {
		return name, true, false
	}
	v, ok := static(c.Args[1])
	return name, false, ok && v != "" && strings.Trim(v, "0") == ""
}

// message tells whether a statement prints a message and succeeds: echo,
// printf or cat, a function of the file whose last command does, or a
// block that ends with one. A function that ends with its own exit or
// return is not one: the jump after its call never runs, or gets its
// status. It returns where the message goes, as far as the statement says,
// and its words: the literal text of the arguments, and for a function its
// name and the text of its own message.
func (st *exitStatusLostState) message(s *syntax.Stmt, depth int) (bool, exitStatusLostFd1, []string) {
	if s.Negated || s.Background || s.Coprocess || depth > 8 {
		return false, 0, nil
	}
	own := exitStatusLostRedirs(s.Redirs)
	switch c := s.Cmd.(type) {
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return false, 0, nil
		}
		first, _ := static(c.Args[0])
		if first == "exec" {
			return false, 0, nil // the shell is replaced: the jump never runs
		}
		name, args := command(c)
		switch name {
		case "echo", "cat":
			return true, own, exitStatusLostText(args)
		case "printf":
			for _, a := range args {
				if v, _ := static(a); strings.HasPrefix(v, "-v") {
					return false, 0, nil // assigns a variable, prints nothing
				}
			}
			return true, own, exitStatusLostText(args)
		}
		fn := st.funcs[first]
		if fn == nil {
			return false, 0, nil
		}
		ok, inner, printed := st.message(fn.Body, depth+1)
		if !ok {
			return false, 0, nil
		}
		words := append([]string{strings.NewReplacer("_", " ", ":", " ", "-", " ", ".", " ").Replace(first)}, printed...)
		return true, exitStatusLostCombine(inner, own), append(words, exitStatusLostText(c.Args[1:])...)
	case *syntax.Block:
		return st.lastMessage(c.Stmts, own, depth)
	case *syntax.Subshell:
		return st.lastMessage(c.Stmts, own, depth)
	}
	return false, 0, nil
}

// lastMessage tells whether the last statement of a list is a message;
// own is where the list's output goes.
func (st *exitStatusLostState) lastMessage(stmts []*syntax.Stmt, own exitStatusLostFd1, depth int) (bool, exitStatusLostFd1, []string) {
	if len(stmts) == 0 {
		return false, 0, nil
	}
	ok, inner, words := st.message(stmts[len(stmts)-1], depth+1)
	return ok, exitStatusLostCombine(inner, own), words
}

// helpBranch reports whether the current list runs when -h or --help was
// asked, where the jump is a success on purpose, even after a usage printed
// on stderr: a -h|--help) branch of a case, the then of an if that tests
// for -h or --help, the right of [[ $1 == -h ]] && or [[ $1 != -h ]] ||.
func (st *exitStatusLostState) helpBranch() bool {
	for i := len(st.stack) - 1; i > 0; i-- {
		switch c := st.stack[i].(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.CaseItem:
			for _, p := range c.Patterns {
				if exitStatusLostHelp(p) {
					return true
				}
			}
			return false
		case *syntax.IfClause:
			for _, s := range c.Cond {
				if exitStatusLostHelp(s) {
					return true
				}
			}
			// An elif or an else runs when the conditions above it failed.
			for i > 1 {
				parent, ok := st.stack[i-1].(*syntax.IfClause)
				if !ok || parent.Else != c {
					break
				}
				i, c = i-1, parent
			}
		case *syntax.BinaryCmd:
			if (c.Op == syntax.AndStmt || c.Op == syntax.OrStmt) && i+1 < len(st.stack) && st.stack[i+1] == c.Y && exitStatusLostHelp(c.X) {
				return true
			}
		}
	}
	return false
}

// exitStatusLostHelp reports whether a node holds the word -h, or a word
// with help in it: --help, help).
func exitStatusLostHelp(n syntax.Node) bool {
	found := false
	syntax.Walk(n, func(n syntax.Node) bool {
		if w, ok := n.(*syntax.Word); ok {
			if v, _ := static(w); v == "-h" || strings.Contains(v, "help") {
				found = true
			}
		}
		return !found
	})
	return found
}

// enclosingFunc returns the name of the function the current node is in,
// or "".
func (st *exitStatusLostState) enclosingFunc() string {
	for i := len(st.stack) - 1; i >= 0; i-- {
		if fn, ok := st.stack[i].(*syntax.FuncDecl); ok && fn.Name != nil {
			return fn.Name.Value
		}
	}
	return ""
}

// inherited returns where the output of the current list goes: the first
// redirection of standard output found going up, or a capture by $( … ) or
// a pipe. A function body stops the search: its callers decide.
func (st *exitStatusLostState) inherited() exitStatusLostFd1 {
	for i := len(st.stack) - 1; i >= 0; i-- {
		switch c := st.stack[i].(type) {
		case *syntax.Stmt:
			if fd1 := exitStatusLostRedirs(c.Redirs); fd1 != exitStatusLostInherit {
				return fd1
			}
		case *syntax.CmdSubst, *syntax.ProcSubst:
			return exitStatusLostElsewhere
		case *syntax.BinaryCmd:
			if (c.Op == syntax.Pipe || c.Op == syntax.PipeAll) && i+1 < len(st.stack) && st.stack[i+1] == c.X {
				return exitStatusLostElsewhere
			}
		case *syntax.FuncDecl:
			return exitStatusLostInherit
		}
	}
	return exitStatusLostInherit
}

// exitStatusLostCombine returns where an output goes: inner, unless it
// inherits outer.
func exitStatusLostCombine(inner, outer exitStatusLostFd1) exitStatusLostFd1 {
	if inner != exitStatusLostInherit {
		return inner
	}
	return outer
}

// exitStatusLostRedirs returns where the redirections of a statement send
// its standard output: to stderr (>&2, 1>&2, >/dev/stderr), elsewhere, or
// nowhere new. They apply left to right: 2>/dev/null >&2 sends it to
// /dev/null.
func exitStatusLostRedirs(redirs []*syntax.Redirect) exitStatusLostFd1 {
	fd1, fd2Moved := exitStatusLostInherit, false
	for _, r := range redirs {
		fd := "1"
		if r.N != nil {
			fd = r.N.Value
		}
		target, _ := static(r.Word)
		switch r.Op {
		case syntax.RdrOut, syntax.AppOut, syntax.RdrClob, syntax.DplOut:
		case syntax.RdrAll, syntax.AppAll:
			fd1, fd2Moved = exitStatusLostTarget(r.Op, target, fd2Moved), true
			continue
		default:
			continue
		}
		switch fd {
		case "1":
			fd1 = exitStatusLostTarget(r.Op, target, fd2Moved)
		case "2":
			if r.Op != syntax.DplOut || target != "2" {
				fd2Moved = true
			}
		}
	}
	return fd1
}

// exitStatusLostTarget returns where an output redirection sends its file
// descriptor.
func exitStatusLostTarget(op syntax.RedirOperator, target string, fd2Moved bool) exitStatusLostFd1 {
	switch {
	case op == syntax.DplOut && target == "1":
		return exitStatusLostInherit
	case op == syntax.DplOut && target == "2" && !fd2Moved:
		return exitStatusLostStderr
	case op != syntax.DplOut && (target == "/dev/stderr" || target == "/dev/fd/2" || target == "/proc/self/fd/2"):
		return exitStatusLostStderr
	}
	return exitStatusLostElsewhere
}

// exitStatusLostText returns the literal text of words, an expansion
// counting as a blank.
func exitStatusLostText(words []*syntax.Word) []string {
	var out []string
	for _, w := range words {
		var b strings.Builder
		for _, part := range w.Parts {
			switch p := part.(type) {
			case *syntax.Lit:
				b.WriteString(p.Value)
			case *syntax.SglQuoted:
				b.WriteString(p.Value)
			case *syntax.DblQuoted:
				for _, inner := range p.Parts {
					if lit, ok := inner.(*syntax.Lit); ok {
						b.WriteString(lit.Value)
					} else {
						b.WriteString(" ")
					}
				}
			default:
				b.WriteString(" ")
			}
		}
		out = append(out, b.String())
	}
	return out
}

// exitStatusLostTraps returns the words of the commands that traps run:
// trap cleanup EXIT, trap 'on_exit $?' EXIT INT. A function among them is
// a trap handler: in an EXIT trap, a bare exit keeps the status of the
// script; in any trap, a bare return keeps the status from before the
// trap.
func exitStatusLostTraps(tree *syntax.File) map[string]bool {
	out := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := command(c)
		if name != "trap" || len(args) == 0 {
			return true
		}
		if v, _ := static(args[0]); v == "--" && len(args) > 1 {
			args = args[1:]
		}
		for _, text := range exitStatusLostText(args[:1]) {
			for _, field := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(" \t\n;&|(){}'\"", r) }) {
				out[field] = true
			}
		}
		return true
	})
	return out
}
