package exittrapstatus

import (
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "exit-trap-status",
		Summary:        "an EXIT trap exits with a status of its own: the script's failure is lost",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(exitTrapStatus)
}

// exitTrapStatus reports the exits of an EXIT trap that turn a failed run
// into a success. When the trap does not exit, bash ends the script with
// the status it was exiting with; a bare exit in the trap keeps it too. An
// exit with a status of its own replaces it: exit 0, exit $? after another
// command of the trap (the status of that command), or a $? that a
// double-quoted trap expands when it is set.
//
// The trap's action is parsed, and the functions of the file it calls are
// followed. Not reported: an exit in a subshell of the trap, which only
// leaves the subshell; an exit under a condition that reads the status ($?,
// a variable the handler saved it in, the handler's arguments); an exit
// with another status, which keeps a failure a failure; a return in a
// handler function, which changes nothing.
func exitTrapStatus(in *check.Inspector) {
	if !in.On("exit-trap-status") {
		return
	}
	s := &exitTrapStatusScan{in: in, funcs: map[string][]*syntax.FuncDecl{}, reported: map[int]bool{}}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil {
			s.funcs[fn.Name.Value] = append(s.funcs[fn.Name.Value], fn)
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if action := exitTrapStatusAction(c); action != nil {
				s.trap(action)
			}
		}
		return true
	})
}

// exitTrapStatusAction returns the action of a trap on EXIT (or 0); nil
// for any other command, for trap -p, and for trap - EXIT, which resets it.
func exitTrapStatusAction(c *syntax.CallExpr) *syntax.Word {
	name, args := check.Command(c)
	if name != "trap" {
		return nil
	}
	if len(args) > 0 {
		if v, _ := check.Static(args[0]); v == "--" {
			args = args[1:]
		}
	}
	if len(args) < 2 {
		return nil
	}
	if v, ok := check.Static(args[0]); ok && strings.HasPrefix(v, "-") {
		return nil
	}
	for _, w := range args[1:] {
		if v, _ := check.Static(w); strings.EqualFold(v, "EXIT") || v == "0" {
			return args[0]
		}
	}
	return nil
}

// exitTrapStatusBody is where the code an EXIT trap runs comes from: the
// text of the trap's action, parsed apart, or a function of the file.
type exitTrapStatusBody struct {
	// offsets maps each byte of the action's text to its offset in the
	// file; nil for a function, whose positions are the file's.
	offsets []int
	// setTime holds the offsets in the text of the $? that bash expands
	// when the trap is set, not when it runs: those of a double-quoted
	// action.
	setTime map[int]bool
}

// exitTrapStatusInFile is the body of a function of the file.
var exitTrapStatusInFile = &exitTrapStatusBody{}

// exitTrapStatusText returns the code a trap's action runs, as bash reads
// it when the trap fires: quotes removed, backslashes undone. Expansions
// are kept as written: bash replaces them when the trap is set.
func exitTrapStatusText(src []byte, w *syntax.Word) (string, *exitTrapStatusBody, bool) {
	b := &exitTrapStatusBody{setTime: map[int]bool{}}
	var text []byte
	add := func(s string, off int) {
		for i := 0; i < len(s); i++ {
			text = append(text, s[i])
			b.offsets = append(b.offsets, off+i)
		}
	}
	raw := func(n syntax.Node) (string, int) {
		return string(src[n.Pos().Offset():n.End().Offset()]), int(n.Pos().Offset())
	}
	unescape := func(lit *syntax.Lit, quoted bool) {
		s, off := raw(lit)
		for i := 0; i < len(s); i++ {
			if s[i] == '\\' && i+1 < len(s) {
				if s[i+1] == '\n' {
					i++
					continue
				}
				if !quoted || strings.IndexByte("$`\"\\", s[i+1]) >= 0 {
					i++
				}
			}
			add(s[i:i+1], off+i)
		}
	}
	expansion := func(p syntax.WordPart) {
		if pe, ok := p.(*syntax.ParamExp); ok && exitTrapStatusIsStatus(pe) {
			b.setTime[len(text)] = true
		}
		add(raw(p))
	}
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			unescape(p, false)
		case *syntax.SglQuoted:
			if p.Dollar {
				return "", nil, false
			}
			add(p.Value, int(p.Pos().Offset())+1)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if lit, ok := inner.(*syntax.Lit); ok {
					unescape(lit, true)
				} else {
					expansion(inner)
				}
			}
		default:
			expansion(part)
		}
	}
	return string(text), b, true
}

// exitTrapStatusScan walks the code of the EXIT traps of a file.
type exitTrapStatusScan struct {
	in       *check.Inspector
	funcs    map[string][]*syntax.FuncDecl
	reported map[int]bool // file offsets of the exits reported
	// For the trap being walked: the functions already walked, and the
	// variables that hold the status the handler saved (rc=$?).
	seen  map[*syntax.FuncDecl]bool
	saved map[string]bool
}

// trap walks the code a trap's action runs.
func (s *exitTrapStatusScan) trap(action *syntax.Word) {
	text, b, ok := exitTrapStatusText(s.in.Src, action)
	if !ok {
		return
	}
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(text), "")
	if err != nil {
		return
	}
	s.seen = map[*syntax.FuncDecl]bool{}
	s.saved = map[string]bool{}
	s.body(file.Stmts, b, false)
}

// body walks the commands of a handler: the action of the trap, or a
// function it calls.
func (s *exitTrapStatusScan) body(list []*syntax.Stmt, b *exitTrapStatusBody, guarded bool) {
	s.save(list)
	for i, st := range list {
		var before *syntax.Stmt
		if i > 0 {
			before = list[i-1]
		}
		s.stmt(st, b, guarded, before)
	}
}

// save records the variables the commands of a handler assign the status
// to: rc=$?, local rc=$?, or local rc=$1 in a function the trap passes $?
// to.
func (s *exitTrapStatusScan) save(list []*syntax.Stmt) {
	for _, st := range list {
		var assigns []*syntax.Assign
		switch c := st.Cmd.(type) {
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				assigns = c.Assigns
			}
		case *syntax.DeclClause:
			assigns = c.Args
		}
		for _, a := range assigns {
			if a.Name != nil && a.Value != nil && s.reads(a.Value) {
				s.saved[a.Name.Value] = true
			}
		}
	}
}

func (s *exitTrapStatusScan) stmts(list []*syntax.Stmt, b *exitTrapStatusBody, guarded bool) {
	for _, st := range list {
		s.stmt(st, b, guarded, nil)
	}
}

// stmt walks a command of a handler, outside the subshells: an exit in a
// pipeline, ( … ), $( … ) or in the background only leaves the subshell.
// guarded is set under a condition that reads the status. before is the
// command that runs just before, in the handler's own list; nil elsewhere.
func (s *exitTrapStatusScan) stmt(st *syntax.Stmt, b *exitTrapStatusBody, guarded bool, before *syntax.Stmt) {
	if st.Background || st.Coprocess {
		return
	}
	switch c := st.Cmd.(type) {
	case *syntax.CallExpr:
		s.call(c, b, guarded, before)
	case *syntax.Block:
		s.stmts(c.Stmts, b, guarded)
	case *syntax.IfClause:
		s.ifClause(c, b, guarded)
	case *syntax.BinaryCmd:
		if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
			s.stmt(c.X, b, guarded, nil)
			s.stmt(c.Y, b, guarded || s.reads(c.X), nil)
		}
	case *syntax.WhileClause:
		s.stmts(c.Cond, b, guarded)
		s.stmts(c.Do, b, guarded || s.readsAll(c.Cond))
	case *syntax.ForClause:
		s.stmts(c.Do, b, guarded)
	case *syntax.CaseClause:
		g := guarded || s.reads(c.Word)
		for _, item := range c.Items {
			s.stmts(item.Stmts, b, g)
		}
	case *syntax.TimeClause:
		if c.Stmt != nil {
			s.stmt(c.Stmt, b, guarded, before)
		}
	}
}

// ifClause walks an if, its elif and else: a condition that reads the
// status guards its branch and the branches after it.
func (s *exitTrapStatusScan) ifClause(c *syntax.IfClause, b *exitTrapStatusBody, guarded bool) {
	s.stmts(c.Cond, b, guarded)
	g := guarded || s.readsAll(c.Cond)
	s.stmts(c.Then, b, g)
	if c.Else != nil {
		s.ifClause(c.Else, b, g)
	}
}

// call checks an exit of a handler, and walks the functions of the file
// it calls.
func (s *exitTrapStatusScan) call(c *syntax.CallExpr, b *exitTrapStatusBody, guarded bool, before *syntax.Stmt) {
	name, args := check.Command(c)
	if name != "exit" {
		for _, fn := range s.funcs[name] {
			if !s.seen[fn] {
				s.seen[fn] = true
				s.function(fn, guarded)
			}
		}
		return
	}
	if guarded || len(args) == 0 {
		return // a bare exit in an EXIT trap exits with the script's status
	}
	if v, ok := check.Static(args[0]); ok {
		if n, err := strconv.Atoi(v); err == nil && n%256 == 0 {
			s.report(c, b, "exit "+v+" in the EXIT trap replaces the script's status: a failed run exits 0; save the status first, rc=$?, and exit \"$rc\"")
		}
		return
	}
	p := exitTrapStatusParam(args[0])
	switch {
	case p == nil:
	case b.setTime[int(p.Pos().Offset())]:
		s.report(c, b, "exit $? in a double-quoted EXIT trap takes the status of when the trap was set: a failed run exits 0; single-quote the trap, save the status first, rc=$?, and exit \"$rc\"")
	case before != nil && s.unrelated(before):
		s.report(c, b, "exit $? in the EXIT trap exits with the status of the command before it: a failed run exits 0 once that command succeeds; save the status first, rc=$?, and exit \"$rc\"")
	}
}

// function walks a function a handler calls. A function whose body is a
// subshell, f() ( … ), cannot exit the script.
func (s *exitTrapStatusScan) function(fn *syntax.FuncDecl, guarded bool) {
	switch body := fn.Body.Cmd.(type) {
	case *syntax.Block:
		s.body(body.Stmts, exitTrapStatusInFile, guarded)
	case *syntax.Subshell:
	default:
		s.stmt(fn.Body, exitTrapStatusInFile, guarded, nil)
	}
}

// exitTrapStatusPlain are common commands of a handler whose status says
// nothing of the script's.
var exitTrapStatusPlain = map[string]bool{
	"rm": true, "rmdir": true, "unlink": true, "echo": true, "printf": true, "kill": true,
	"wait": true, "sleep": true, "cd": true, "popd": true, "pushd": true, "umount": true,
	"true": true, ":": true, "mv": true, "cp": true, "touch": true, "mkdir": true,
	"chmod": true, "chown": true, "ln": true, "logger": true, "sync": true, "trap": true,
	"unset": true, "set": true, "shopt": true,
}

// unrelated reports whether the status of a command of a handler has
// nothing to do with the script's: an assignment, local, a common command
// (rm, echo, kill, wait…), or a function of the file that neither reads $?
// nor returns a status. A function that does may hand the script's status
// on: cleanup() { local rc=$?; …; return "$rc"; }.
func (s *exitTrapStatusScan) unrelated(st *syntax.Stmt) bool {
	if _, ok := st.Cmd.(*syntax.DeclClause); ok {
		return true // local rc=$? succeeds, local x=$(false) too
	}
	c, ok := st.Cmd.(*syntax.CallExpr)
	if !ok || st.Negated {
		return false
	}
	if len(c.Args) == 0 {
		return !exitTrapStatusSubst(st) // rc=$? is a success
	}
	if s.reads(st) {
		return false // cleanup "$rc" may return it
	}
	name, args := check.Command(c)
	if name == "wait" && len(args) > 0 {
		return false // wait "$pid" hands on the status of a job
	}
	if s.funcs[name] == nil {
		return exitTrapStatusPlain[name]
	}
	return !s.handsOn(name, map[string]bool{})
}

// handsOn reports whether a function of the file, or one it calls, reads
// $? or returns a status.
func (s *exitTrapStatusScan) handsOn(name string, seen map[string]bool) bool {
	if seen[name] {
		return false
	}
	seen[name] = true
	found := false
	for _, fn := range s.funcs[name] {
		check.WalkBody(fn, false, func(n syntax.Node) bool {
			switch x := n.(type) {
			case *syntax.ParamExp:
				found = found || exitTrapStatusIsStatus(x)
			case *syntax.CallExpr:
				callee, args := check.Command(x)
				found = found || (callee == "return" && len(args) > 0) ||
					(s.funcs[callee] != nil && s.handsOn(callee, seen))
			}
			return !found
		})
	}
	return found
}

// exitTrapStatusSubst reports whether a command holds a $( … ): an
// assignment then takes its status.
func exitTrapStatusSubst(n syntax.Node) bool {
	found := false
	syntax.Walk(n, func(n syntax.Node) bool {
		_, ok := n.(*syntax.CmdSubst)
		found = found || ok
		return !found
	})
	return found
}

// reads reports whether code reads the status: $?, a variable the handler
// saved it in, or the handler's arguments ($1, $@, $#), which may carry it.
func (s *exitTrapStatusScan) reads(n syntax.Node) bool {
	found := false
	syntax.Walk(n, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.ParamExp:
			if x.Param != nil {
				v := x.Param.Value
				found = found || v == "?" || v == "@" || v == "*" || v == "#" || exitTrapStatusDigits(v)
			}
		case *syntax.Lit:
			found = found || s.saved[x.Value]
		}
		return !found
	})
	return found
}

func (s *exitTrapStatusScan) readsAll(list []*syntax.Stmt) bool {
	for _, st := range list {
		if s.reads(st) {
			return true
		}
	}
	return false
}

// report records a finding on an exit, once even when several traps run
// it.
func (s *exitTrapStatusScan) report(c *syntax.CallExpr, b *exitTrapStatusBody, msg string) {
	off := int(c.Pos().Offset())
	if b.offsets != nil {
		off = b.offsets[off]
	}
	if s.reported[off] {
		return
	}
	s.reported[off] = true
	before := string(s.in.Src[:off])
	s.in.AddAt("exit-trap-status", 1+strings.Count(before, "\n"), off-strings.LastIndexByte(before, '\n'), 1, msg)
}

// exitTrapStatusParam returns the expansion of a word that is only $?,
// "$?" or ${?}; nil for any other word.
func exitTrapStatusParam(w *syntax.Word) *syntax.ParamExp {
	parts := w.Parts
	if len(parts) == 1 {
		if dq, ok := parts[0].(*syntax.DblQuoted); ok {
			parts = dq.Parts
		}
	}
	if len(parts) != 1 {
		return nil
	}
	if p, ok := parts[0].(*syntax.ParamExp); ok && exitTrapStatusIsStatus(p) {
		return p
	}
	return nil
}

// exitTrapStatusIsStatus reports whether an expansion is $? as it is.
func exitTrapStatusIsStatus(p *syntax.ParamExp) bool {
	return p.Param != nil && p.Param.Value == "?" && !p.Excl && !p.Length && !p.Width &&
		p.Index == nil && p.Slice == nil && p.Repl == nil && p.Exp == nil
}

// exitTrapStatusDigits reports whether a parameter name is positional: 1,
// 2, 10.
func exitTrapStatusDigits(v string) bool {
	if v == "" {
		return false
	}
	for _, r := range v {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
