package shortcircuitatend

import (
	"strings"
	"unicode"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "short-circuit-at-end",
		Summary:        "a function or a script ends with test && command: it fails when the test is false",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(shortCircuitAtEnd)
}

// shortCircuitAtEnd reports a function, or a file, whose last command is a
// test && command list: when the test is false, the list, and so the
// function, returns 1, which stops a set -e caller. The author meant "do
// it when the test holds", not "fail when it does not".
func shortCircuitAtEnd(in *check.Inspector) {
	if !in.On("short-circuit-at-end") {
		return
	}
	completers := shortCircuitAtEndCompleters(in.Tree)
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil || completers[fn.Name.Value] || shortCircuitAtEndCompletion(fn) {
			continue
		}
		role := shortCircuitAtEndRole(fn.Name.Value)
		for _, s := range shortCircuitAtEndLists(shortCircuitAtEndBody(fn), nil) {
			if shortCircuitAtEndReported(role, shortCircuitAtEndKindOf(s.Cmd.(*syntax.BinaryCmd))) {
				in.Add("short-circuit-at-end", s.Pos(), 1, "the function ends with a test && command: it returns 1 when the test is false, which stops a set -e caller; use if … then … fi, or add return 0")
			}
		}
	}
	if len(in.Tree.Stmts) == 0 {
		return
	}
	msg := "the script ends with a test && command: it exits 1 when the test is false, and a source of it returns 1, which stops a set -e caller; use if … then … fi"
	if check.ReliabilityLibrary(in) {
		msg = "the library ends with a test && command: source returns 1 when the test is false, which stops a set -e script that sources it; use if … then … fi"
	}
	for _, s := range shortCircuitAtEndLists(in.Tree.Stmts[len(in.Tree.Stmts)-1], nil) {
		if shortCircuitAtEndReported(shortCircuitAtEndProcedure, shortCircuitAtEndKindOf(s.Cmd.(*syntax.BinaryCmd))) {
			in.Add("short-circuit-at-end", s.Pos(), 1, msg)
		}
	}
}

// shortCircuitAtEndReported reports whether a list that ends a function of
// a role is a mistake: in a procedure, any action; in a check or a lookup,
// whose status may be its answer, only an assignment or an error.
func shortCircuitAtEndReported(role, kind int) bool {
	switch role {
	case shortCircuitAtEndProcedure:
		return kind == shortCircuitAtEndAct || kind == shortCircuitAtEndEffect
	case shortCircuitAtEndLookup:
		return kind == shortCircuitAtEndEffect
	}
	return false
}

// shortCircuitAtEndCompleters returns the functions a file registers with
// complete -F.
func shortCircuitAtEndCompleters(tree *syntax.File) map[string]bool {
	names := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		if name, _ := check.Static(c.Args[0]); name != "complete" {
			return true
		}
		for i := 1; i+1 < len(c.Args); i++ {
			if opt, _ := check.Static(c.Args[i]); opt == "-F" {
				fn, _ := check.Static(c.Args[i+1])
				names[fn] = true
			}
		}
		return true
	})
	return names
}

// shortCircuitAtEndBody returns the body of a function. The parser reads
// f() { … } && complete -F f f as a function whose body is the whole
// list, where bash defines f as { … } and runs the list at the top level.
func shortCircuitAtEndBody(fn *syntax.FuncDecl) *syntax.Stmt {
	body := fn.Body
	for {
		list, ok := body.Cmd.(*syntax.BinaryCmd)
		if !ok {
			return body
		}
		body = list.X
	}
}

// shortCircuitAtEndCompletion reports whether a function is completion
// code: it reads or sets COMPREPLY or COMP_*, or calls compgen, compopt,
// complete or bash-completion's _comp_* helpers. Readline ignores the
// status of a completion function, and the helpers of bash-completion
// return 1 on purpose when they complete nothing.
func shortCircuitAtEndCompletion(fn *syntax.FuncDecl) bool {
	found := false
	check.WalkBody(fn, false, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ParamExp:
			found = found || (c.Param != nil && shortCircuitAtEndCompletionName(c.Param.Value))
		case *syntax.Assign:
			found = found || (c.Name != nil && shortCircuitAtEndCompletionName(c.Name.Value))
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				name, _ := check.Static(c.Args[0])
				found = found || shortCircuitAtEndCompletionName(name)
			}
		}
		return !found
	})
	return found
}

// shortCircuitAtEndCompletionName reports whether a variable or a command
// belongs to programmable completion.
func shortCircuitAtEndCompletionName(name string) bool {
	switch name {
	case "COMPREPLY", "compgen", "compopt", "complete", "_init_completion", "_filedir", "_get_comp_words_by_ref":
		return true
	}
	return strings.HasPrefix(name, "COMP_") || strings.HasPrefix(name, "_comp_")
}

// The roles of a function, read from its name.
const (
	// shortCircuitAtEndProcedure does something: its status says whether
	// it worked.
	shortCircuitAtEndProcedure = iota
	// shortCircuitAtEndAnswer returns its result as its status, on
	// purpose: a predicate (is_ready, has_key, file_exists, func_lalib_p),
	// or a test function (bashx's test_*, shunit2's testX), whose status is
	// the verdict.
	shortCircuitAtEndAnswer
	// shortCircuitAtEndLookup may fail on purpose when its test is false:
	// a check (check_port, verify_sum) or a lookup (get_pid, find_config).
	// A list that assigns is still wrong there, and so is one that reports
	// an error: its test is false when all is well.
	shortCircuitAtEndLookup
)

// shortCircuitAtEndRole tells the role of a function from its name.
func shortCircuitAtEndRole(name string) int {
	if strings.HasPrefix(name, "test_") || (strings.HasPrefix(name, "test") && len(name) > 4 && unicode.IsUpper(rune(name[4]))) {
		return shortCircuitAtEndAnswer
	}
	words := shortCircuitAtEndWords(name)
	if shortCircuitAtEndPredicate(words) {
		return shortCircuitAtEndAnswer
	}
	for _, w := range words {
		switch w {
		case "check", "verify", "validate", "assert", "get", "find", "lookup", "locate", "resolve", "detect", "calc", "list":
			return shortCircuitAtEndLookup
		}
	}
	return shortCircuitAtEndProcedure
}

// shortCircuitAtEndPredicate reports whether the words of a name make a
// predicate: is_ready, git::has_changes, isReady, in_array, file_exists,
// db_ready, func_lalib_p.
func shortCircuitAtEndPredicate(words []string) bool {
	if len(words) == 0 {
		return false
	}
	for _, w := range words {
		switch w {
		case "is", "has", "have", "can", "should", "must", "needs", "supports", "contains", "does":
			return true
		}
	}
	switch words[0] {
	case "in", "exists":
		return true
	}
	switch words[len(words)-1] {
	case "exists", "available", "installed", "running", "enabled", "present",
		"ready", "alive", "healthy", "reachable", "valid", "empty", "dirty", "readable", "writable", "executable":
		return true
	case "p":
		return len(words) > 1 // func_lalib_p, Lisp style
	}
	return false
}

// shortCircuitAtEndWords splits a name into lower-case words, on _ - : . /
// and camelCase: git::isClean gives git, is, clean.
func shortCircuitAtEndWords(name string) []string {
	var words []string
	var b strings.Builder
	flush := func() {
		if b.Len() > 0 {
			words = append(words, strings.ToLower(b.String()))
			b.Reset()
		}
	}
	lower := false
	for _, r := range name {
		if strings.ContainsRune("_-:./", r) {
			flush()
			lower = false
			continue
		}
		if unicode.IsUpper(r) && lower {
			flush()
		}
		b.WriteRune(r)
		lower = unicode.IsLower(r) || unicode.IsDigit(r)
	}
	flush()
	return words
}

// shortCircuitAtEndLists appends to out the && lists whose status is the
// status of s: s itself, or the last command of the { … } group, ( … )
// subshell, or branch of if or case it ends with.
func shortCircuitAtEndLists(s *syntax.Stmt, out []*syntax.Stmt) []*syntax.Stmt {
	if s.Negated || s.Background || s.Coprocess {
		return out // ! and & make the status
	}
	last := func(stmts []*syntax.Stmt) {
		if len(stmts) > 0 {
			out = shortCircuitAtEndLists(stmts[len(stmts)-1], out)
		}
	}
	switch c := s.Cmd.(type) {
	case *syntax.Block:
		last(c.Stmts)
	case *syntax.Subshell:
		last(c.Stmts)
	case *syntax.IfClause:
		// then, elif … then, else; an if whose conditions all fail
		// returns 0.
		for e := c; e != nil; e = e.Else {
			last(e.Then)
		}
	case *syntax.CaseClause:
		for i, item := range c.Items {
			// ;& and ;;& go on to the next branch.
			if item.Op == syntax.Break || i == len(c.Items)-1 {
				last(item.Stmts)
			}
		}
	case *syntax.BinaryCmd:
		if c.Op == syntax.AndStmt {
			out = append(out, s)
		}
	}
	return out
}

// What the last command of an && list does.
const (
	// shortCircuitAtEndNone: the list does not start with a test, or its
	// last command is a test or a query whose status is the point
	// (grep -q, is_ready): the list is a predicate, or a chain of steps
	// (cd "$d" && make) that fails when a step fails, as it should.
	shortCircuitAtEndNone = iota
	// shortCircuitAtEndPrint prints what the test checked:
	// [[ -n $v ]] && echo "$v", a lookup that fails when it finds nothing.
	shortCircuitAtEndPrint
	// shortCircuitAtEndAct runs a command.
	shortCircuitAtEndAct
	// shortCircuitAtEndEffect does what no function returns as its
	// answer: sets a variable, exits, reports an error (die, usage,
	// log::error) or writes to standard error.
	shortCircuitAtEndEffect
)

// shortCircuitAtEndKindOf tells what an && list does when its first
// command is a test, shortCircuitAtEndNone when it is not.
func shortCircuitAtEndKindOf(c *syntax.BinaryCmd) int {
	first := c.X
	for {
		list, ok := first.Cmd.(*syntax.BinaryCmd)
		if !ok || list.Op != syntax.AndStmt || first.Negated {
			break
		}
		first = list.X
	}
	if !shortCircuitAtEndTest(first) {
		return shortCircuitAtEndNone
	}
	kind := shortCircuitAtEndKind(c.Y)
	if kind == shortCircuitAtEndAct && shortCircuitAtEndPrints(c.Y, first) {
		return shortCircuitAtEndPrint
	}
	return kind
}

// shortCircuitAtEndTest reports whether a command is a test, whose false
// is an answer and not a failure: [[ ]], [ ], test, (( )), a negated
// command, whether a command exists (command -v, type, hash, which), a
// predicate (is_ready), and lists of them.
func shortCircuitAtEndTest(s *syntax.Stmt) bool {
	if s.Background {
		return false
	}
	if s.Negated {
		return true
	}
	switch c := s.Cmd.(type) {
	case *syntax.TestClause, *syntax.ArithmCmd:
		return true
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return false
		}
		switch name, _ := check.Static(c.Args[0]); name {
		case "[", "test", "type", "hash", "which":
			return true
		case "command":
			return shortCircuitAtEndCommandV(c)
		default:
			return shortCircuitAtEndPredicate(shortCircuitAtEndWords(name))
		}
	case *syntax.BinaryCmd:
		if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
			return shortCircuitAtEndTest(c.X) && shortCircuitAtEndTest(c.Y)
		}
	}
	return false
}

// shortCircuitAtEndCommandV reports whether a call is command -v or -V,
// which tells whether a command exists.
func shortCircuitAtEndCommandV(c *syntax.CallExpr) bool {
	if len(c.Args) < 2 {
		return false
	}
	name, _ := check.Static(c.Args[0])
	opt, _ := check.Static(c.Args[1])
	return name == "command" && (opt == "-v" || opt == "-V")
}

// shortCircuitAtEndKind tells what a command does: act, assign, fail, or
// nothing but a status that is the point (shortCircuitAtEndNone).
func shortCircuitAtEndKind(s *syntax.Stmt) int {
	if s.Negated || s.Background {
		return shortCircuitAtEndNone
	}
	if shortCircuitAtEndToStderr(s) {
		return shortCircuitAtEndEffect // echo "error: …" >&2
	}
	switch c := s.Cmd.(type) {
	case *syntax.Block:
		// { …; exit 1; } fails, { x=1; echo; } assigns, { …; return; }
		// sets the status itself.
		if len(c.Stmts) == 0 {
			return shortCircuitAtEndNone
		}
		kind := shortCircuitAtEndKind(c.Stmts[len(c.Stmts)-1])
		for _, st := range c.Stmts {
			if other := shortCircuitAtEndKind(st); kind != shortCircuitAtEndNone && other > kind {
				kind = other
			}
		}
		return kind
	case *syntax.Subshell:
		if len(c.Stmts) == 0 || shortCircuitAtEndKind(c.Stmts[len(c.Stmts)-1]) == shortCircuitAtEndNone {
			return shortCircuitAtEndNone
		}
		return shortCircuitAtEndAct // exit and assignments end with the subshell
	case *syntax.BinaryCmd:
		// The status of a pipeline is the status of its last command.
		if (c.Op == syntax.Pipe || c.Op == syntax.PipeAll) && shortCircuitAtEndKind(c.Y) != shortCircuitAtEndNone {
			return shortCircuitAtEndAct
		}
	case *syntax.ArithmCmd:
		if shortCircuitAtEndAssigns(c.X) {
			return shortCircuitAtEndEffect // (( n += 1 )), not (( n > 1 ))
		}
	case *syntax.LetClause:
		return shortCircuitAtEndEffect
	case *syntax.DeclClause:
		for _, flag := range check.ReliabilityDeclFlags(c) {
			if strings.ContainsAny(flag, "fF") {
				return shortCircuitAtEndNone // declare -F f tells whether f exists
			}
		}
		return shortCircuitAtEndEffect
	case *syntax.IfClause, *syntax.CaseClause, *syntax.WhileClause, *syntax.ForClause, *syntax.FuncDecl:
		return shortCircuitAtEndAct
	case *syntax.CallExpr:
		return shortCircuitAtEndCallKind(c)
	}
	return shortCircuitAtEndNone
}

// shortCircuitAtEndAssigns reports whether an arithmetic expression
// assigns a variable.
func shortCircuitAtEndAssigns(x syntax.ArithmExpr) bool {
	found := false
	syntax.Walk(x, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.BinaryArithm:
			found = found || check.IsArithmAssign(c.Op)
		case *syntax.UnaryArithm:
			found = found || c.Op == syntax.Inc || c.Op == syntax.Dec
		}
		return !found
	})
	return found
}

// shortCircuitAtEndCallKind tells what a call does.
func shortCircuitAtEndCallKind(c *syntax.CallExpr) int {
	if len(c.Args) == 0 {
		return shortCircuitAtEndEffect // x=1
	}
	if shortCircuitAtEndCommandV(c) {
		return shortCircuitAtEndNone
	}
	name, args := check.Command(c)
	switch {
	case name == "exit":
		return shortCircuitAtEndEffect
	case name == "" || shortCircuitAtEndCompletionName(name):
		return shortCircuitAtEndNone // "$@", $cmd: no telling; compopt: completion code
	case shortCircuitAtEndRole(name) != shortCircuitAtEndProcedure:
		return shortCircuitAtEndNone // is_ready, check_port, get_pid: their status is the point
	}
	if words := shortCircuitAtEndWords(name); len(words) > 0 {
		switch words[len(words)-1] {
		case "die", "fatal", "abort", "panic", "bail", "usage", "error", "err", "fail", "warn", "warning":
			return shortCircuitAtEndEffect // log::error, die
		}
	}
	if letters, ok := shortCircuitAtEndQueries[name]; ok {
		if letters == "" || shortCircuitAtEndHasOption(args, letters) {
			return shortCircuitAtEndNone
		}
	}
	if subs, ok := shortCircuitAtEndQuerySubcommands[name]; ok {
		if sub, ok := shortCircuitAtEndSubcommand(args); !ok || strings.Contains(" "+subs+" ", " "+sub+" ") {
			return shortCircuitAtEndNone
		}
	}
	if name == "printf" && shortCircuitAtEndHasOption(args, "v") {
		return shortCircuitAtEndEffect
	}
	return shortCircuitAtEndAct
}

// shortCircuitAtEndQueries are the commands whose status is their answer.
// A non-empty value lists the short options that make the command a
// query; without them it acts (kill acts, kill -0 asks).
var shortCircuitAtEndQueries = map[string]string{
	"[": "", "test": "", "true": "", "false": "", ":": "", "return": "",
	"grep": "", "egrep": "", "fgrep": "", "rg": "", "type": "", "hash": "", "which": "",
	"cmp": "", "diff": "", "pgrep": "", "pidof": "", "getent": "", "id": "", "ping": "",
	"mountpoint": "", "read": "", "wait": "", "kill": "0", "nc": "z", "ncat": "z", "netcat": "z",
}

// shortCircuitAtEndQuerySubcommands are the subcommands that ask a
// question: systemctl is-active, git rev-parse.
var shortCircuitAtEndQuerySubcommands = map[string]string{
	"systemctl": "is-active is-enabled is-failed is-system-running",
	"git":       "rev-parse show-ref merge-base cat-file check-ignore check-ref-format ls-remote ls-files diff diff-index diff-files",
}

// shortCircuitAtEndSubcommand returns the first argument that is not an
// option, past the value of git -C dir and -c key=value; false when it is
// not a literal.
func shortCircuitAtEndSubcommand(args []*syntax.Word) (string, bool) {
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if !ok {
			return "", false
		}
		if !strings.HasPrefix(v, "-") {
			return v, true
		}
		if v == "-C" || v == "-c" {
			i++
		}
	}
	return "", true
}

// shortCircuitAtEndHasOption reports whether one of the arguments is a
// short option among letters.
func shortCircuitAtEndHasOption(args []*syntax.Word, letters string) bool {
	for _, w := range args {
		v, _ := check.Static(w)
		if len(v) > 1 && v[0] == '-' && v[1] != '-' && strings.ContainsAny(v[1:], letters) {
			return true
		}
	}
	return false
}

// shortCircuitAtEndToStderr reports whether a command writes its output to
// standard error: >&2, 1>&2, >/dev/stderr.
func shortCircuitAtEndToStderr(s *syntax.Stmt) bool {
	for _, r := range s.Redirs {
		if r.N != nil && r.N.Value != "1" {
			continue
		}
		v, _ := check.Static(r.Word)
		if (r.Op == syntax.DplOut && v == "2") || (r.Op == syntax.RdrOut && v == "/dev/stderr") {
			return true
		}
	}
	return false
}

// shortCircuitAtEndPrints reports whether an action prints, to standard
// output, a variable that the test reads: [[ -n $v ]] && echo "[$v]"
// prints v when there is one, and fails like grep when there is none.
func shortCircuitAtEndPrints(action, test *syntax.Stmt) bool {
	c, ok := action.Cmd.(*syntax.CallExpr)
	if !ok || len(action.Redirs) > 0 {
		return false
	}
	name, args := check.Command(c)
	words := shortCircuitAtEndWords(name)
	if name != "echo" && name != "printf" && name != "cat" && (len(words) == 0 || words[len(words)-1] != "print") {
		return false
	}
	read := shortCircuitAtEndReads(test)
	for _, w := range args {
		for name := range shortCircuitAtEndReads(w) {
			if read[name] {
				return true
			}
		}
	}
	return false
}

// shortCircuitAtEndReads returns the variables a node reads: $v, ${v},
// and the names of an arithmetic expression, (( v > 0 )).
func shortCircuitAtEndReads(n syntax.Node) map[string]bool {
	read := map[string]bool{}
	syntax.Walk(n, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ParamExp:
			if c.Param != nil {
				read[c.Param.Value] = true
			}
		case *syntax.ArithmCmd, *syntax.ArithmExp:
			syntax.Walk(c, func(n syntax.Node) bool {
				if w, ok := n.(*syntax.Word); ok && check.Identifier.MatchString(w.Lit()) {
					read[w.Lit()] = true
				}
				return true
			})
		}
		return true
	})
	return read
}
