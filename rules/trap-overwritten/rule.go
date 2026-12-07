package trapoverwritten

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "trap-overwritten",
		Summary:        "a trap replaces an earlier trap on the same signal: the first never runs",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(trapOverwritten)
}

// trapOverwrittenSignals are the signals the rule follows, as trap takes
// them: in any case, with the SIG prefix for real signals, or by number.
// DEBUG is left out: debuggers set it and change it on purpose.
var trapOverwrittenSignals = map[string]string{
	"EXIT": "EXIT", "0": "EXIT",
	"HUP": "HUP", "SIGHUP": "HUP", "1": "HUP",
	"INT": "INT", "SIGINT": "INT", "2": "INT",
	"QUIT": "QUIT", "SIGQUIT": "QUIT", "3": "QUIT",
	"TERM": "TERM", "SIGTERM": "TERM", "15": "TERM",
	"ERR":    "ERR",
	"RETURN": "RETURN",
}

// trapOverwrittenTrap is a trap command that changes the handler of
// signals the rule follows.
type trapOverwrittenTrap struct {
	call    *syntax.CallExpr
	signals []string
	// handler is the code the trap sets, as trapOverwrittenNormal writes
	// it; "" for a reset (trap - INT), an ignore (trap '' INT), or a
	// handler bashq cannot read (trap "$cleanup" EXIT).
	handler string
}

// trapOverwrittenBranch is one branch of an if, a case or a ||, in one
// run of the code that holds it: two events in two branches of the same
// group never both happen.
type trapOverwrittenBranch struct{ group, index int }

// trapOverwrittenEnd marks an event that happens in a branch that ends
// with exit, or with return from a frame: what comes after that branch
// (in that frame, or anywhere for exit) does not run after the event.
type trapOverwrittenEnd struct {
	branch trapOverwrittenBranch
	frame  int // -1 for exit
}

// trapOverwrittenEvent is a trap setting one signal, at one point of a run.
type trapOverwrittenEvent struct {
	trap   *trapOverwrittenTrap
	signal string
	path   []trapOverwrittenBranch
	frames []int            // the function calls in progress; the last runs the trap
	decl   *syntax.FuncDecl // the function that runs the trap, nil outside functions
	ends   []trapOverwrittenEnd
}

// trapOverwrittenTracer lists, in the order they run, the traps that one
// shell runs: the code of a file, a function or a subshell, and the
// functions of the file it calls, in place. The code that runs in a
// subshell, ( … ), $( … ), a pipeline or a background command, has traps
// of its own and is traced on its own.
type trapOverwrittenTracer struct {
	in      *check.Inspector
	traps   map[*syntax.CallExpr]*trapOverwrittenTrap
	funcs   map[string]*syntax.FuncDecl
	setters map[*syntax.FuncDecl]bool // functions that set a trap, themselves or through a call
	reached map[*syntax.FuncDecl]bool // functions traced so far
	bodies  map[string]string         // handlers, with the code of the functions they call
	partial bool                      // the root is not the file: its callers' traps are unknown
	events  []*trapOverwrittenEvent
	path    []trapOverwrittenBranch
	frames  []int
	decls   []*syntax.FuncDecl
	groups  int
	calls   int
}

// trapOverwrittenMaxCalls bounds the function calls traced from one root.
const trapOverwrittenMaxCalls = 500

// trapOverwritten reports a trap that sets a handler on a signal that
// already has another one, set earlier in the same run: the first handler
// never runs. The top level, each subshell and each function the file
// does not call are traced, following the calls to the functions of the
// file; two events in different branches of an if, a case or a || are not
// compared.
func trapOverwritten(in *check.Inspector) {
	if !in.On("trap-overwritten") {
		return
	}
	t := &trapOverwrittenTracer{in: in, traps: map[*syntax.CallExpr]*trapOverwrittenTrap{}, funcs: map[string]*syntax.FuncDecl{}}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil {
			t.funcs[fn.Name.Value] = fn
		}
	}
	if t.funcs["trap"] != nil {
		// A function named trap wraps the builtin, and may chain.
		return
	}
	read := map[string]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if tr := trapOverwrittenParse(in, c, read); tr != nil {
				t.traps[c] = tr
			}
		}
		return true
	})
	if read[""] || !trapOverwrittenShared(t.traps) {
		return
	}
	t.setters = trapOverwrittenSetters(t)
	t.reached, t.bodies = map[*syntax.FuncDecl]bool{}, map[string]string{}
	reported := map[*syntax.CallExpr]bool{}
	scan := func(root syntax.Node) {
		t.trace(root)
		for j, e := range t.events {
			if e.trap.handler == "" || read[e.signal] || reported[e.trap.call] {
				continue
			}
			if old := t.replaced(j); old != nil {
				reported[e.trap.call] = true
				in.Add("trap-overwritten", e.trap.call.Pos(), 1, fmt.Sprintf("this trap on %s replaces the one at line %d: its handler never runs; set one trap that calls both cleanups", e.signal, old.trap.call.Pos().Line()))
			}
		}
	}
	for _, root := range trapOverwrittenRoots(in.Tree) {
		scan(root)
	}
	// A function is traced where it is called, with the traps of its
	// callers. Those the file does not call, a library's, are traced on
	// their own; then those left, which only call each other.
	called := trapOverwrittenCalled(t)
	for _, all := range []bool{false, true} {
		for _, fn := range check.FuncDecls(in.Tree) {
			if t.setters[fn] && !t.reached[fn] && (all || !called[fn]) {
				scan(fn)
			}
		}
	}
}

// trapOverwrittenCalled returns the functions of the file that code
// outside their own body calls.
func trapOverwrittenCalled(t *trapOverwrittenTracer) map[*syntax.FuncDecl]bool {
	called := map[*syntax.FuncDecl]bool{}
	syntax.Walk(t.in.Tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			name, _ := check.Static(c.Args[0])
			if fn := t.funcs[name]; fn != nil && (c.Pos().Offset() < fn.Pos().Offset() || c.Pos().Offset() >= fn.End().Offset()) {
				called[fn] = true
			}
		}
		return true
	})
	return called
}

// trapOverwrittenArgs returns the arguments of a trap command (trap,
// builtin trap, command trap), and false for any other command.
func trapOverwrittenArgs(c *syntax.CallExpr) ([]*syntax.Word, bool) {
	args := c.Args
	for len(args) > 0 {
		name, ok := check.Static(args[0])
		switch {
		case !ok:
			return nil, false
		case name == "trap":
			return args[1:], true
		case name != "builtin" && name != "command":
			return nil, false
		}
		args = args[1:]
	}
	return nil, false
}

// trapOverwrittenParse reads a trap command. It returns the signals it
// changes, nil when it changes none the rule follows, and records in read
// the signals whose handler it prints (trap -p EXIT): a file that reads
// them chains them. "" in read stands for every signal.
func trapOverwrittenParse(in *check.Inspector, c *syntax.CallExpr, read map[string]bool) *trapOverwrittenTrap {
	args, ok := trapOverwrittenArgs(c)
	if !ok {
		return nil
	}
	if len(args) == 0 {
		read[""] = true
		return nil
	}
	if opt, ok := check.Static(args[0]); ok && opt == "--" {
		args = args[1:]
	} else if ok && strings.HasPrefix(opt, "-") && opt != "-" {
		if strings.ContainsAny(opt, "pP") {
			trapOverwrittenRead(args[1:], read)
		}
		return nil
	}
	if len(args) == 0 {
		return nil
	}
	tr := &trapOverwrittenTrap{call: c}
	signals := args[1:]
	action, literal := check.Static(args[0])
	switch {
	case len(args) == 1 || (literal && trapOverwrittenNumber(action)):
		// trap INT, trap 2 15: every operand is a signal to reset.
		signals = args
	case literal && action == "-":
		// trap - INT: a reset.
	case literal:
		tr.handler = trapOverwrittenNormal(action)
	case strings.TrimSpace(check.Prefix(args[0])) != "":
		tr.handler = trapOverwrittenNormal(string(in.Src[args[0].Pos().Offset():args[0].End().Offset()]))
	}
	for _, w := range signals {
		v, _ := check.Static(w)
		if name := trapOverwrittenSignals[strings.ToUpper(v)]; name != "" {
			tr.signals = append(tr.signals, name)
		}
	}
	if len(tr.signals) == 0 {
		return nil
	}
	return tr
}

// trapOverwrittenRead records the signals trap -p prints: all of them with
// no operand, or with one bashq cannot read.
func trapOverwrittenRead(args []*syntax.Word, read map[string]bool) {
	if len(args) == 0 {
		read[""] = true
	}
	for _, w := range args {
		v, ok := check.Static(w)
		if !ok {
			read[""] = true
		} else if name := trapOverwrittenSignals[strings.ToUpper(v)]; name != "" {
			read[name] = true
		}
	}
}

// trapOverwrittenShared reports whether two traps change the same signal.
func trapOverwrittenShared(traps map[*syntax.CallExpr]*trapOverwrittenTrap) bool {
	count := map[string]int{}
	for _, tr := range traps {
		for _, sig := range tr.signals {
			if count[sig]++; count[sig] > 1 {
				return true
			}
		}
	}
	return false
}

// trapOverwrittenNumber reports whether s is an unsigned number: trap 2 15
// resets the signals 2 and 15.
func trapOverwrittenNumber(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// trapOverwrittenBraces matches a plain ${name}.
var trapOverwrittenBraces = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// trapOverwrittenNormal returns code as the rule compares it: without
// double quotes, ${name} written $name, blanks collapsed, so that
// rm -rf "${tmp}" and rm -rf $tmp are the same handler.
func trapOverwrittenNormal(code string) string {
	code = trapOverwrittenBraces.ReplaceAllString(strings.ReplaceAll(code, `"`, ""), "$$$1")
	return strings.TrimRight(strings.Join(strings.Fields(code), " "), "; ")
}

// trapOverwrittenSetters returns the functions that set a trap, in their
// body or through the functions of the file they call.
func trapOverwrittenSetters(t *trapOverwrittenTracer) map[*syntax.FuncDecl]bool {
	sets := map[*syntax.FuncDecl]bool{}
	calls := map[*syntax.FuncDecl][]*syntax.FuncDecl{}
	for _, fn := range t.funcs {
		check.WalkBody(fn, true, func(n syntax.Node) bool {
			if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
				if t.traps[c] != nil {
					sets[fn] = true
				} else if name, _ := check.Static(c.Args[0]); t.funcs[name] != nil {
					calls[fn] = append(calls[fn], t.funcs[name])
				}
			}
			return true
		})
	}
	for changed := true; changed; {
		changed = false
		for fn, callees := range calls {
			for _, g := range callees {
				if sets[g] && !sets[fn] {
					sets[fn], changed = true, true
				}
			}
		}
	}
	return sets
}

// trapOverwrittenRoots returns the code that runs in a shell of its own:
// the file, each subshell, each command of a pipeline or run in the
// background.
func trapOverwrittenRoots(tree *syntax.File) []syntax.Node {
	roots := []syntax.Node{tree}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			roots = append(roots, x)
		case *syntax.CoprocClause:
			roots = append(roots, x.Stmt)
		case *syntax.Stmt:
			if x.Background || x.Coprocess || x.Disown {
				roots = append(roots, x.Cmd)
			}
		case *syntax.BinaryCmd:
			if x.Op == syntax.Pipe || x.Op == syntax.PipeAll {
				roots = append(roots, x.X, x.Y)
			}
		}
		return true
	})
	return roots
}

// trace lists the trap events of one root, from scratch.
func (t *trapOverwrittenTracer) trace(root syntax.Node) {
	t.events, t.path, t.groups, t.calls = nil, nil, 0, 0
	t.frames, t.decls = []int{0}, []*syntax.FuncDecl{nil}
	_, file := root.(*syntax.File)
	t.partial = !file
	switch x := root.(type) {
	case *syntax.FuncDecl:
		t.decls[0] = x
		t.reached[x] = true
		t.walk(x.Body)
	case *syntax.Subshell:
		t.stmts(x.Stmts)
	case *syntax.CmdSubst:
		t.stmts(x.Stmts)
	case *syntax.ProcSubst:
		t.stmts(x.Stmts)
	case *syntax.Stmt:
		// A side of a pipeline: walk its command, even when it runs in the
		// background as a whole.
		if x.Cmd != nil {
			t.walk(x.Cmd)
		}
	default:
		t.walk(root)
	}
}

func (t *trapOverwrittenTracer) stmts(list []*syntax.Stmt) {
	for _, s := range list {
		t.walk(s)
	}
}

// walk adds the events of the code of n that runs in the current shell.
func (t *trapOverwrittenTracer) walk(n syntax.Node) {
	syntax.Walk(n, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.FuncDecl, *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst, *syntax.CoprocClause:
			return false
		case *syntax.Stmt:
			return !x.Background && !x.Coprocess && !x.Disown
		case *syntax.BinaryCmd:
			switch x.Op {
			case syntax.Pipe, syntax.PipeAll:
				return false
			case syntax.OrStmt:
				// a || b: b runs when a fails, an alternative.
				g := t.group()
				t.branch(g, 0, []*syntax.Stmt{x.X})
				t.branch(g, 1, []*syntax.Stmt{x.Y})
				return false
			}
		case *syntax.IfClause:
			t.stmts(x.Cond)
			g := t.group()
			t.branch(g, 0, x.Then)
			if x.Else != nil {
				t.path = append(t.path, trapOverwrittenBranch{g, 1})
				t.walk(x.Else)
				t.path = t.path[:len(t.path)-1]
			}
			return false
		case *syntax.CaseClause:
			g := t.group()
			for i, item := range x.Items {
				t.branch(g, i, item.Stmts)
			}
			return false
		case *syntax.CallExpr:
			t.call(x)
			return false
		}
		return true
	})
}

func (t *trapOverwrittenTracer) group() int {
	t.groups++
	return t.groups
}

// branch walks one branch of a group, and marks its events when it ends
// with exit or return.
func (t *trapOverwrittenTracer) branch(group, index int, list []*syntax.Stmt) {
	b := trapOverwrittenBranch{group, index}
	t.path = append(t.path, b)
	start := len(t.events)
	t.stmts(list)
	t.path = t.path[:len(t.path)-1]
	frame, ends := t.ends(list, 0)
	if !ends {
		return
	}
	for _, e := range t.events[start:] {
		e.ends = append(e.ends, trapOverwrittenEnd{b, frame})
	}
}

// ends reports whether a list of statements ends the run (exit, exec of a
// command, a function of the file that ends with exit; frame -1) or the
// current function (return; its frame).
func (t *trapOverwrittenTracer) ends(list []*syntax.Stmt, depth int) (int, bool) {
	if len(list) == 0 || depth > 8 {
		return 0, false
	}
	last := list[len(list)-1]
	switch x := last.Cmd.(type) {
	case *syntax.Block:
		return t.ends(x.Stmts, depth+1)
	case *syntax.CallExpr:
		if len(x.Args) == 0 || last.Background {
			return 0, false
		}
		name, _ := check.Static(x.Args[0])
		switch {
		case name == "exit" || (name == "exec" && len(x.Args) > 1):
			return -1, true
		case name == "return":
			return t.frames[len(t.frames)-1], true
		case t.funcs[name] != nil:
			if body, ok := t.funcs[name].Body.Cmd.(*syntax.Block); ok {
				if frame, ok := t.ends(body.Stmts, depth+1); ok && frame == -1 {
					return -1, true
				}
			}
		}
	}
	return 0, false
}

// call adds the events of a trap, or of the function of the file it calls.
func (t *trapOverwrittenTracer) call(c *syntax.CallExpr) {
	if tr := t.traps[c]; tr != nil {
		for _, sig := range tr.signals {
			t.events = append(t.events, &trapOverwrittenEvent{
				trap: tr, signal: sig,
				path:   append([]trapOverwrittenBranch(nil), t.path...),
				frames: append([]int(nil), t.frames...),
				decl:   t.decls[len(t.decls)-1],
			})
		}
		return
	}
	if len(c.Args) == 0 {
		return
	}
	name, _ := check.Static(c.Args[0])
	fn := t.funcs[name]
	if fn == nil || !t.setters[fn] || t.calls >= trapOverwrittenMaxCalls {
		return
	}
	for _, d := range t.decls {
		if d == fn {
			return // recursion
		}
	}
	t.calls++
	t.reached[fn] = true
	t.frames = append(t.frames, t.calls)
	t.decls = append(t.decls, fn)
	t.walk(fn.Body)
	t.frames = t.frames[:len(t.frames)-1]
	t.decls = t.decls[:len(t.decls)-1]
}

// replaced returns the event whose handler event j replaces: the last
// event before it on the same signal that can run before it, when that
// event sets another handler, one that neither contains the other. A
// handler changed for a while is not reported: neither the trap that
// changes it, when a later one puts it back, nor the one that puts it
// back.
func (t *trapOverwrittenTracer) replaced(j int) *trapOverwrittenEvent {
	e := t.events[j]
	k := t.previous(j, e)
	if k < 0 {
		return nil
	}
	old := t.events[k]
	if old.trap.handler == "" || t.chained(old.trap.handler, e.trap.handler) {
		return nil
	}
	if p := t.previous(k, old, e); p >= 0 {
		if t.events[p].trap.handler != "" && t.chained(t.events[p].trap.handler, e.trap.handler) {
			return nil // e puts back the handler old replaced
		}
	} else if t.partial && t.setElsewhere(e, old) {
		// What old replaced was set before this subshell or function ran:
		// e puts back a handler the file sets elsewhere.
		return nil
	}
	for n := j + 1; n < len(t.events); n++ {
		next := t.events[n]
		if next.signal != e.signal || !trapOverwrittenFollows(e, next) || !trapOverwrittenFollows(old, next) {
			continue
		}
		if next.trap.handler != "" && t.chained(old.trap.handler, next.trap.handler) {
			return nil // a later trap puts back the handler e replaces
		}
		break
	}
	return old
}

// setElsewhere reports whether a trap of the file other than those of
// events e and old sets the handler of e on its signal.
func (t *trapOverwrittenTracer) setElsewhere(e, old *trapOverwrittenEvent) bool {
	for _, tr := range t.traps {
		if tr == e.trap || tr == old.trap || tr.handler == "" || !t.chained(tr.handler, e.trap.handler) {
			continue
		}
		for _, sig := range tr.signals {
			if sig == e.signal {
				return true
			}
		}
	}
	return false
}

// previous returns the index of the last event before index j on the
// signal of later[0] that can run before each of the later events, or -1.
func (t *trapOverwrittenTracer) previous(j int, later ...*trapOverwrittenEvent) int {
	for k := j - 1; k >= 0; k-- {
		if t.events[k].signal != later[0].signal {
			continue
		}
		follows := true
		for _, e := range later {
			follows = follows && trapOverwrittenFollows(t.events[k], e)
		}
		if follows {
			return k
		}
	}
	return -1
}

// trapOverwrittenFollows reports whether the handler event a sets can
// still be in force when event b, later in the trace, runs.
func trapOverwrittenFollows(a, b *trapOverwrittenEvent) bool {
	if trapOverwrittenExclusive(a, b) {
		return false
	}
	frameA, frameB := a.frames[len(a.frames)-1], b.frames[len(b.frames)-1]
	if a.decl == b.decl && frameA != frameB {
		// Two calls of one function: each is compared with itself.
		return false
	}
	// The RETURN trap of a function that has returned has run.
	return a.signal != "RETURN" || trapOverwrittenHas(b.frames, frameA)
}

// trapOverwrittenExclusive reports whether event b, later than a, cannot
// run after it: they are in two branches of one if, case or ||, or a ends
// in a branch that exits, or returns from a function b runs in.
func trapOverwrittenExclusive(a, b *trapOverwrittenEvent) bool {
	in := map[int]int{}
	for _, br := range b.path {
		in[br.group] = br.index
	}
	for _, br := range a.path {
		if i, ok := in[br.group]; ok && i != br.index {
			return true
		}
	}
	for _, end := range a.ends {
		if i, ok := in[end.branch.group]; ok && i == end.branch.index {
			continue
		}
		if end.frame < 0 || trapOverwrittenHas(b.frames, end.frame) {
			return true
		}
	}
	return false
}

func trapOverwrittenHas(frames []int, frame int) bool {
	for _, f := range frames {
		if f == frame {
			return true
		}
	}
	return false
}

// chained reports whether one handler contains the other, as text or
// through the functions of the file it calls: the new one chains the old
// (trap 'stop; cleanup' EXIT after trap cleanup EXIT), keeps part of it,
// or is the same.
func (t *trapOverwrittenTracer) chained(a, b string) bool {
	return trapOverwrittenContains(t.expand(a), b) || trapOverwrittenContains(t.expand(b), a)
}

// expand returns a handler followed by the bodies of the functions of the
// file it calls, and of those they call.
func (t *trapOverwrittenTracer) expand(handler string) string {
	if code, ok := t.bodies[handler]; ok {
		return code
	}
	var b strings.Builder
	b.WriteString(handler)
	seen := map[*syntax.FuncDecl]bool{}
	queue := []string{handler}
	for len(queue) > 0 {
		text := queue[0]
		queue = queue[1:]
		for _, word := range strings.FieldsFunc(text, func(r rune) bool { return r > 127 || !trapOverwrittenNameByte(byte(r)) }) {
			fn := t.funcs[word]
			if fn == nil || seen[fn] {
				continue
			}
			seen[fn] = true
			body := trapOverwrittenNormal(string(t.in.Src[fn.Body.Pos().Offset():fn.Body.End().Offset()]))
			b.WriteString("\n" + body)
			queue = append(queue, body)
		}
	}
	t.bodies[handler] = b.String()
	return t.bodies[handler]
}

// trapOverwrittenContains reports whether text holds sub, not as a part of
// a longer name: cleanup is not in my_cleanup, nor in $cleanup.
func trapOverwrittenContains(text, sub string) bool {
	for i := 0; i <= len(text); {
		k := strings.Index(text[i:], sub)
		if k < 0 {
			return false
		}
		k += i
		end := k + len(sub)
		before := k > 0 && (trapOverwrittenNameByte(text[k-1]) || strings.IndexByte("${/", text[k-1]) >= 0)
		after := end < len(text) && trapOverwrittenNameByte(text[end])
		if !before && !after {
			return true
		}
		i = k + 1
	}
	return false
}

func trapOverwrittenNameByte(c byte) bool {
	return c == '_' || c == '-' || c == ':' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
