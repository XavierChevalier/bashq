package errtrapwithouterrtrace

import (
	"slices"
	"strings"
	"unicode"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "err-trap-without-errtrace",
		Summary:        "trap … ERR without set -E: it does not fire in functions",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(errTrapWithoutErrtrace)
}

// errTrapWithoutErrtraceMessage is the message of a finding.
const errTrapWithoutErrtraceMessage = "trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace)"

// errTrapWithoutErrtrace reports an ERR trap in a file where errtrace is
// never turned on, when the file runs code that the trap reaches only with
// errtrace: a function, a $( … ), a ( … ). Without errtrace, bash clears
// the ERR trap in functions and subshells: a command that fails there does
// not run the handler, and under set -e a failure in a function stops the
// script without it.
//
// It is a project check: errtrace counts when it is turned on in a file
// loaded with the file of the trap (one it sources, or one that sources
// it), and the functions of these files run under its trap.
func errTrapWithoutErrtrace(p *check.Workspace) {
	if !p.On("err-trap-without-errtrace") {
		return
	}
	traps := make([]*syntax.CallExpr, len(p.Files))
	found := false
	for i, f := range p.Files {
		// errtrace is an option of bash: sh has no ERR trap.
		if shell, _ := check.ConventionsShebang(check.Lines(f.Src)[0]); shell != "" && !strings.HasPrefix(shell, "bash") {
			continue
		}
		traps[i] = errTrapWithoutErrtraceFirst(f.Tree)
		found = found || traps[i] != nil
	}
	if !found {
		return
	}
	groups := check.DeadcodeGroups(p.Files)
	for i, f := range p.Files {
		if traps[i] == nil {
			continue
		}
		loaded := errTrapWithoutErrtraceLoaded(f, groups)
		if slices.ContainsFunc(loaded, errTrapWithoutErrtraceOn) || !errTrapWithoutErrtraceMatters(f, loaded) {
			continue
		}
		pos := traps[i].Pos()
		p.Add(f, "err-trap-without-errtrace", int(pos.Line()), int(pos.Col()), 1, errTrapWithoutErrtraceMessage)
	}
}

// errTrapWithoutErrtraceLoaded returns the files loaded with f, f first:
// the files it sources, and those that source it, with the files they
// source.
func errTrapWithoutErrtraceLoaded(f *check.ProjectFile, groups [][]*check.ProjectFile) []*check.ProjectFile {
	out := []*check.ProjectFile{f}
	for _, group := range groups {
		if !slices.Contains(group, f) {
			continue
		}
		for _, g := range group {
			if !slices.Contains(out, g) {
				out = append(out, g)
			}
		}
	}
	return out
}

// errTrapWithoutErrtraceWalk walks a tree like syntax.Walk, and gives visit
// the ancestors of each node, the innermost last.
func errTrapWithoutErrtraceWalk(node syntax.Node, visit func(n syntax.Node, stack []syntax.Node) bool) {
	var stack []syntax.Node
	syntax.Walk(node, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if !visit(n, stack) {
			return false
		}
		stack = append(stack, n)
		return true
	})
}

// errTrapWithoutErrtraceScope returns the function that holds a node, nil
// at the top level, and whether the node runs in a subshell of it: ( … ),
// $( … ), <( … ), or a part of a pipeline.
func errTrapWithoutErrtraceScope(stack []syntax.Node) (fn *syntax.FuncDecl, sub bool) {
	for i := len(stack) - 1; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *syntax.FuncDecl:
			return n, sub
		case *syntax.Subshell, *syntax.ProcSubst:
			sub = true
		case *syntax.CmdSubst:
			// ${ …;} runs in the shell itself.
			sub = sub || !(n.TempFile || n.ReplyVar)
		case *syntax.BinaryCmd:
			sub = sub || n.Op == syntax.Pipe || n.Op == syntax.PipeAll
		}
	}
	return nil, sub
}

// errTrapWithoutErrtraceAction returns the action of a trap command that
// sets a handler, and its signals in upper case. The action is nil for
// trap - ERR and trap 2 ERR (reset), trap "" ERR (ignore), trap ERR,
// trap -p, and an action bashq cannot read (trap "$handler" ERR).
func errTrapWithoutErrtraceAction(c *syntax.CallExpr) (*syntax.Word, []string) {
	name, args := check.Command(c)
	if name != "trap" {
		return nil, nil
	}
	if len(args) > 0 {
		if v, _ := check.Static(args[0]); v == "--" {
			args = args[1:]
		}
	}
	if len(args) < 2 {
		return nil, nil
	}
	action := args[0]
	if v, ok := check.Static(action); ok {
		if v == "" || strings.HasPrefix(v, "-") || strings.Trim(v, "0123456789") == "" {
			return nil, nil
		}
	} else if check.Prefix(action) == "" {
		return nil, nil
	}
	var signals []string
	for _, w := range args[1:] {
		if v, ok := check.Static(w); ok {
			signals = append(signals, strings.ToUpper(v))
		}
	}
	return action, signals
}

// errTrapWithoutErrtraceIsErr reports whether a command sets a handler on
// ERR (or err: bash ignores the case).
func errTrapWithoutErrtraceIsErr(c *syntax.CallExpr) bool {
	_, signals := errTrapWithoutErrtraceAction(c)
	for _, s := range signals {
		if s == "ERR" {
			return true
		}
	}
	return false
}

// errTrapWithoutErrtraceFirst returns the first trap command of a file that
// sets a handler on ERR outside subshells: a trap set in ( … ) only lasts
// as long as the subshell.
func errTrapWithoutErrtraceFirst(tree *syntax.File) *syntax.CallExpr {
	var first *syntax.CallExpr
	errTrapWithoutErrtraceWalk(tree, func(n syntax.Node, stack []syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && errTrapWithoutErrtraceIsErr(c) {
			if _, sub := errTrapWithoutErrtraceScope(stack); !sub {
				first = c
			}
		}
		return first == nil
	})
	return first
}

// errTrapWithoutErrtraceOn reports whether a file turns errtrace on: -E or
// -o errtrace in its shebang, or anywhere in the file, in a function too,
// set -E (in any combination of letters: set -Eeuo pipefail),
// set -o errtrace, or shopt -s -o errtrace.
func errTrapWithoutErrtraceOn(f *check.ProjectFile) bool {
	if first := check.Lines(f.Src)[0]; strings.HasPrefix(first, "#!") {
		fields := strings.Fields(strings.TrimPrefix(first, "#!"))
		for i := 1; i < len(fields); i++ {
			field := fields[i]
			if !strings.HasPrefix(field, "-") || strings.HasPrefix(field, "--") {
				continue
			}
			if strings.Contains(field, "E") || (strings.HasSuffix(field, "o") && i+1 < len(fields) && fields[i+1] == "errtrace") {
				return true
			}
		}
	}
	on := false
	syntax.Walk(f.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || on {
			return !on
		}
		name, words := check.Command(c)
		var args []string
		for _, w := range words {
			v, ok := check.Static(w)
			if !ok && strings.HasPrefix(check.Prefix(w), "-") {
				// set -$opts: bashq cannot read it; give it the benefit
				// of the doubt.
				v = "-E"
			}
			args = append(args, v)
		}
		switch name {
		case "set":
			on = errTrapWithoutErrtraceSet(args)
		case "shopt":
			flags, errtrace := "", false
			for _, arg := range args {
				if strings.HasPrefix(arg, "-") {
					flags += arg
				}
				errtrace = errtrace || arg == "errtrace"
			}
			on = errtrace && strings.Contains(flags, "s") && strings.Contains(flags, "o")
		}
		return !on
	})
	return on
}

// errTrapWithoutErrtraceSet reports whether the arguments of set turn
// errtrace on: -E, -eE, -Eeuo pipefail, -o errtrace. The options end at
// --, or at the first argument that is not one.
func errTrapWithoutErrtraceSet(args []string) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if len(arg) < 2 || (arg[0] != '-' && arg[0] != '+') || arg == "--" {
			return false
		}
		if arg[0] == '-' && strings.Contains(arg, "E") {
			return true
		}
		if strings.Contains(arg, "o") && i+1 < len(args) {
			i++
			if arg[0] == '-' && args[i] == "errtrace" {
				return true
			}
		}
	}
	return false
}

// errTrapWithoutErrtraceBlock is a function, or the top level of a file
// (decl nil), with the commands it runs.
type errTrapWithoutErrtraceBlock struct {
	file  *check.ProjectFile
	decl  *syntax.FuncDecl
	calls []errTrapWithoutErrtraceCall
}

// errTrapWithoutErrtraceCall is a command run in a block.
type errTrapWithoutErrtraceCall struct {
	name string // the command, past the wrappers
	trap bool   // a trap that sets a handler on ERR
	sub  bool   // run in a subshell of the block
	end  uint   // the offset after the command
}

// errTrapWithoutErrtraceBlocks returns the top level and the functions of
// a set of files, with the commands each one runs, in source order.
func errTrapWithoutErrtraceBlocks(loaded []*check.ProjectFile) []*errTrapWithoutErrtraceBlock {
	var out []*errTrapWithoutErrtraceBlock
	for _, g := range loaded {
		top := &errTrapWithoutErrtraceBlock{file: g}
		byDecl := map[*syntax.FuncDecl]*errTrapWithoutErrtraceBlock{}
		out = append(out, top)
		errTrapWithoutErrtraceWalk(g.Tree, func(n syntax.Node, stack []syntax.Node) bool {
			switch x := n.(type) {
			case *syntax.FuncDecl:
				if x.Name != nil {
					byDecl[x] = &errTrapWithoutErrtraceBlock{file: g, decl: x}
					out = append(out, byDecl[x])
				}
			case *syntax.CallExpr:
				fn, sub := errTrapWithoutErrtraceScope(stack)
				b := top
				if fn != nil {
					b = byDecl[fn]
				}
				if name, _ := check.Command(x); b != nil && name != "" {
					b.calls = append(b.calls, errTrapWithoutErrtraceCall{name: name, trap: errTrapWithoutErrtraceIsErr(x), sub: sub, end: x.End().Offset()})
				}
			}
			return true
		})
	}
	return out
}

// errTrapWithoutErrtraceHandlers returns the names of the functions that
// handle traps: those a trap action of the files mentions (trap 'on_error
// $LINENO' ERR, trap cleanup EXIT), and those only they call. Their code
// runs in the trap, not under it.
func errTrapWithoutErrtraceHandlers(loaded []*check.ProjectFile, blocks []*errTrapWithoutErrtraceBlock) map[string]bool {
	defined := map[string]bool{}
	callers := map[string][]*errTrapWithoutErrtraceBlock{}
	for _, b := range blocks {
		if b.decl != nil {
			defined[b.decl.Name.Value] = true
		}
		for _, c := range b.calls {
			callers[c.name] = append(callers[c.name], b)
		}
	}
	handlers := map[string]bool{}
	for _, g := range loaded {
		syntax.Walk(g.Tree, func(n syntax.Node) bool {
			c, ok := n.(*syntax.CallExpr)
			if !ok {
				return true
			}
			action, _ := errTrapWithoutErrtraceAction(c)
			if action == nil {
				return true
			}
			text := string(g.Src[action.Pos().Offset():action.End().Offset()])
			for _, word := range strings.FieldsFunc(text, func(r rune) bool {
				return !(r == '_' || r == ':' || r == '-' || r == '.' || unicode.IsLetter(r) || unicode.IsDigit(r))
			}) {
				handlers[word] = handlers[word] || defined[word]
			}
			return true
		})
	}
	for changed := true; changed; {
		changed = false
		for name := range defined {
			if handlers[name] || len(callers[name]) == 0 {
				continue
			}
			only := true
			for _, b := range callers[name] {
				only = only && b.decl != nil && handlers[b.decl.Name.Value]
			}
			if only {
				handlers[name], changed = true, true
			}
		}
	}
	return handlers
}

// errTrapWithoutErrtraceHolders returns the functions that set the ERR
// trap, or call one that does, outside a subshell, and their names: the
// trap is not set yet when they start, and their own commands after it
// run under it, errtrace or not.
func errTrapWithoutErrtraceHolders(blocks []*errTrapWithoutErrtraceBlock) (map[*syntax.FuncDecl]bool, map[string]bool) {
	decls, names := map[*syntax.FuncDecl]bool{}, map[string]bool{}
	for changed := true; changed; {
		changed = false
		for _, b := range blocks {
			if b.decl == nil || decls[b.decl] {
				continue
			}
			for _, c := range b.calls {
				if !c.sub && (c.trap || names[c.name]) {
					decls[b.decl], names[b.decl.Name.Value], changed = true, true, true
					break
				}
			}
		}
	}
	return decls, names
}

// errTrapWithoutErrtraceMatters reports whether errtrace changes something
// for the ERR trap of a file: whether the file, or a file loaded with it,
// runs code the trap reaches only with errtrace.
//
// Every function counts, but the handlers and the functions that set the
// trap (errTrapWithoutErrtraceHandlers, errTrapWithoutErrtraceHolders).
// Then a ( … ), <( … ), $( … ) or compound part of a pipeline of the file
// counts, after the trap is set, unless:
//   - it is in a condition (if, while, until, left of && or ||), where
//     bash does not run the ERR trap, errtrace or not;
//   - its status reaches the trap anyway: x=$(cmd), ( cd dir && make ), a
//     single command or list whose failure is the status of the assignment
//     or of the subshell, which the trap sees.
func errTrapWithoutErrtraceMatters(f *check.ProjectFile, loaded []*check.ProjectFile) bool {
	blocks := errTrapWithoutErrtraceBlocks(loaded)
	handlers := errTrapWithoutErrtraceHandlers(loaded, blocks)
	holders, holderNames := errTrapWithoutErrtraceHolders(blocks)
	for _, b := range blocks {
		if b.decl != nil && !handlers[b.decl.Name.Value] && !holders[b.decl] {
			return true
		}
	}
	// Where the trap is set, in the top level of the file (key nil) and in
	// its functions that set it.
	start := map[*syntax.FuncDecl]uint{}
	for _, b := range blocks {
		if b.file != f {
			continue
		}
		for _, c := range b.calls {
			if !c.sub && (c.trap || holderNames[c.name]) {
				start[b.decl] = c.end
				break
			}
		}
	}
	return errTrapWithoutErrtraceSubshell(f, func(n syntax.Node, fn *syntax.FuncDecl) bool {
		s, ok := start[fn]
		return ok && n.Pos().Offset() >= s && (fn == nil || !handlers[fn.Name.Value])
	})
}

// errTrapWithoutErrtraceSubshell reports whether a file runs, where covered
// says the trap is set, a subshell whose failures the trap misses without
// errtrace.
func errTrapWithoutErrtraceSubshell(f *check.ProjectFile, covered func(n syntax.Node, fn *syntax.FuncDecl) bool) bool {
	cond := map[*syntax.Stmt]bool{}
	piped := map[*syntax.Stmt]bool{}
	exempt := map[*syntax.CmdSubst]bool{}
	found := false
	errTrapWithoutErrtraceWalk(f.Tree, func(n syntax.Node, stack []syntax.Node) bool {
		var stmt *syntax.Stmt // the statement of n
		if len(stack) > 0 {
			stmt, _ = stack[len(stack)-1].(*syntax.Stmt)
		}
		candidate := false
		switch x := n.(type) {
		case *syntax.Stmt:
			if cond[x] {
				return false
			}
		case *syntax.CallExpr:
			if name, _ := check.Command(x); name == "trap" {
				return false // its words run before the trap is set
			}
			if cs := errTrapWithoutErrtraceAssigned(x); cs != nil && stmt != nil && !stmt.Background {
				exempt[cs] = true
			}
		case *syntax.IfClause:
			for _, s := range x.Cond {
				cond[s] = true
			}
		case *syntax.WhileClause:
			for _, s := range x.Cond {
				cond[s] = true
			}
		case *syntax.BinaryCmd:
			switch x.Op {
			case syntax.AndStmt, syntax.OrStmt:
				cond[x.X] = true
			case syntax.Pipe, syntax.PipeAll:
				piped[x.X], piped[x.Y] = true, true
				candidate = errTrapWithoutErrtraceCompound(x.X.Cmd) || errTrapWithoutErrtraceCompound(x.Y.Cmd)
			}
		case *syntax.Subshell:
			candidate = stmt == nil || piped[stmt] || stmt.Background || !errTrapWithoutErrtraceSimple(x.Stmts)
		case *syntax.CmdSubst:
			candidate = !exempt[x] && !x.TempFile && !x.ReplyVar && !errTrapWithoutErrtraceSafe(x.Stmts)
		case *syntax.ProcSubst:
			candidate = true
		}
		if candidate {
			fn, _ := errTrapWithoutErrtraceScope(stack)
			found = covered(n, fn)
		}
		return !found
	})
	return found
}

// errTrapWithoutErrtraceAssigned returns the command substitution of a
// plain assignment, x=$(cmd), when it is the only one and holds a single
// command or list: the status of the assignment is its status, and the
// trap sees its failure.
func errTrapWithoutErrtraceAssigned(c *syntax.CallExpr) *syntax.CmdSubst {
	if len(c.Args) > 0 {
		return nil
	}
	var substs []*syntax.CmdSubst
	for _, a := range c.Assigns {
		syntax.Walk(a, func(n syntax.Node) bool {
			if cs, ok := n.(*syntax.CmdSubst); ok {
				substs = append(substs, cs)
				return false
			}
			return true
		})
	}
	if len(substs) != 1 || !errTrapWithoutErrtraceSimple(substs[0].Stmts) {
		return nil
	}
	return substs[0]
}

// errTrapWithoutErrtraceSafeCommands do not fail on the arguments scripts
// give them: $(dirname "$0"), $(date +%F) have no error for the trap to
// catch.
var errTrapWithoutErrtraceSafeCommands = map[string]bool{
	"basename": true, "dirname": true, "pwd": true, "echo": true, "printf": true,
	"date": true, "uname": true, "whoami": true, "hostname": true, "id": true, "nproc": true,
}

// errTrapWithoutErrtraceSafe reports whether a body runs a single command
// that does not fail.
func errTrapWithoutErrtraceSafe(stmts []*syntax.Stmt) bool {
	if len(stmts) != 1 {
		return false
	}
	c, ok := stmts[0].Cmd.(*syntax.CallExpr)
	if !ok {
		return false
	}
	name, _ := check.Command(c)
	return errTrapWithoutErrtraceSafeCommands[name]
}

// errTrapWithoutErrtraceSimple reports whether a body is a single command,
// or commands joined by &&, || or |: its status is that of the failed
// command.
func errTrapWithoutErrtraceSimple(stmts []*syntax.Stmt) bool {
	return len(stmts) == 1 && errTrapWithoutErrtraceSimpleStmt(stmts[0])
}

func errTrapWithoutErrtraceSimpleStmt(s *syntax.Stmt) bool {
	if s.Background || s.Coprocess {
		return false
	}
	switch c := s.Cmd.(type) {
	case *syntax.CallExpr, *syntax.TestClause:
		return true
	case *syntax.BinaryCmd:
		return errTrapWithoutErrtraceSimpleStmt(c.X) && errTrapWithoutErrtraceSimpleStmt(c.Y)
	}
	return false
}

// errTrapWithoutErrtraceCompound reports whether a part of a pipeline is a
// compound command, which runs several commands in the subshell of the
// part: cmd | while read -r line; do …; done.
func errTrapWithoutErrtraceCompound(cmd syntax.Command) bool {
	switch cmd.(type) {
	case *syntax.Block, *syntax.IfClause, *syntax.WhileClause, *syntax.ForClause, *syntax.CaseClause, *syntax.Subshell:
		return true
	}
	return false
}
