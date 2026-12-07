package getoptsoptind

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "getopts-optind",
		Summary:        "getopts in a function without local OPTIND: the next call parses nothing",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(getoptsOptind)
}

// getoptsOptind reports, once per function, the first getopts of a
// function that does not reset OPTIND. getopts keeps its place in the
// global OPTIND: the first call of the function leaves it past its
// options, and the next call starts there, so it misses its options or
// reads operands as options. local OPTIND, even without a value, starts
// each call over. A function that runs once (main "$@") has no next call
// and is not reported.
func getoptsOptind(in *check.Inspector) {
	if !in.On("getopts-optind") {
		return
	}
	f := getoptsOptindScan(in)
	for _, fn := range f.unreset {
		if f.runsOnce(fn) {
			continue
		}
		name := fn.Name.Value
		in.Add("getopts-optind", f.first[fn].Pos(), 1, fmt.Sprintf("getopts in %s without local OPTIND: the next call of %s starts where this one stopped, and ignores its options; add local OPTIND at the top of %s", name, name, name))
	}
}

// getoptsOptindFile is what the rule reads of a file: the functions that
// run getopts, those that reset OPTIND, and where each function is called.
type getoptsOptindFile struct {
	script bool // not a library: no other file calls its functions
	// first is the first getopts of each function that runs one, in its
	// own body: not in a subshell, nor in a function it declares.
	first map[*syntax.FuncDecl]*syntax.Word
	// unreset are the functions that run getopts and never reset OPTIND,
	// in source order.
	unreset []*syntax.FuncDecl
	// resets holds the functions that assign, declare or unset OPTIND.
	resets map[*syntax.FuncDecl]bool
	// leaky are the functions that run getopts without local OPTIND: they
	// leave OPTIND moved for the code that runs after them.
	leaky []*syntax.FuncDecl
	// topLevel is true when getopts runs outside functions too.
	topLevel bool
	// refs are the words that name each function of the file. For a
	// function the file never names, they are the calls whose command is
	// an expansion that may run it: "cmd_$1" for cmd_build, "$@".
	refs map[string][]getoptsOptindRef
}

// getoptsOptindRef is a word that names a function, or a call that may
// run it.
type getoptsOptindRef struct {
	call   bool             // the word is the command of a call: f "$@"
	scope  *syntax.FuncDecl // the function it is in, nil at the top level
	inLoop bool             // in a loop of that function, or of the top level
	stmt   *syntax.Stmt     // the command it is in
	list   syntax.Node      // the node that holds stmt: a list of commands
}

func getoptsOptindScan(in *check.Inspector) *getoptsOptindFile {
	f := &getoptsOptindFile{
		script: !check.ReliabilityLibrary(in),
		first:  map[*syntax.FuncDecl]*syntax.Word{},
		resets: map[*syntax.FuncDecl]bool{},
		refs:   map[string][]getoptsOptindRef{},
	}
	names := map[string]bool{}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		names[fn.Name.Value] = true
		local := false
		check.WalkBody(fn, true, func(n syntax.Node) bool {
			if w := getoptsOptindCall(n); w != nil && f.first[fn] == nil {
				f.first[fn] = w
			}
			reset, isLocal := getoptsOptindReset(n)
			f.resets[fn] = f.resets[fn] || reset
			local = local || isLocal
			return true
		})
		if f.first[fn] == nil {
			continue
		}
		if !local {
			f.leaky = append(f.leaky, fn)
		}
		if !f.resets[fn] {
			f.unreset = append(f.unreset, fn)
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.FuncDecl, *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			return false
		}
		f.topLevel = f.topLevel || getoptsOptindCall(n) != nil
		return true
	})
	// Walk calls visit(nil) when it leaves a node: stack holds the
	// ancestors of the node visited.
	type dynamicCall struct {
		prefix string
		ref    getoptsOptindRef
	}
	var dynamic []dynamicCall
	var stack []syntax.Node
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		switch c := n.(type) {
		case *syntax.Word:
			if v, ok := check.Static(c); ok && names[v] {
				ref := getoptsOptindWhere(stack)
				if call, ok := stack[len(stack)-1].(*syntax.CallExpr); ok {
					cmd, args := check.Command(call)
					ref.call = cmd == v && call.Args[len(call.Args)-len(args)-1] == c
				}
				f.refs[v] = append(f.refs[v], ref)
			}
		case *syntax.CallExpr:
			// "cmd_$1" "$@" may call any function whose name starts
			// with cmd_; "$@", any function.
			if len(c.Args) > 0 {
				if _, ok := check.Static(c.Args[0]); !ok {
					ref := getoptsOptindWhere(stack)
					ref.call = true
					dynamic = append(dynamic, dynamicCall{check.Prefix(c.Args[0]), ref})
				}
			}
		}
		stack = append(stack, n)
		return true
	})
	for name := range names {
		if len(f.refs[name]) > 0 {
			continue
		}
		for _, d := range dynamic {
			if strings.HasPrefix(name, d.prefix) {
				f.refs[name] = append(f.refs[name], d.ref)
			}
		}
	}
	return f
}

// getoptsOptindWhere returns where a node is, from its ancestors: in which
// command and list of commands, in which function, and whether in a loop
// of that function or of the top level.
func getoptsOptindWhere(ancestors []syntax.Node) getoptsOptindRef {
	var ref getoptsOptindRef
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch n := ancestors[i].(type) {
		case *syntax.Stmt:
			if ref.stmt == nil && i > 0 {
				ref.stmt, ref.list = n, ancestors[i-1]
			}
		case *syntax.FuncDecl:
			ref.scope = n
			return ref
		case *syntax.WhileClause, *syntax.ForClause:
			ref.inLoop = true
		}
	}
	return ref
}

// runsOnce reports whether no call of the function fn can start where an
// earlier getopts stopped: the file calls it once, outside any loop, from
// a function that resets OPTIND, or from the top level of a script, or
// from a function that runs once itself. From the top level, OPTIND must
// not have moved before the call: no getopts at the top level, and no
// other function that runs once with getopts and without local OPTIND
// called in the same list of commands.
func (f *getoptsOptindFile) runsOnce(fn *syntax.FuncDecl) bool {
	calls, fresh, ok := f.chain(fn.Name.Value)
	if !ok || fresh {
		return ok
	}
	if !f.script || f.topLevel {
		return false
	}
	for _, g := range f.leaky {
		if g == fn {
			continue
		}
		if other, _, ok := f.chain(g.Name.Value); ok && getoptsOptindInSequence(calls, other) {
			return false
		}
	}
	return true
}

// chain follows the one call of the function name up through the
// functions that call it, each once, to the top level: it returns these
// calls, the innermost first. fresh is true when it stops at a function
// that resets OPTIND, where each call starts over. ok is false when a
// function on the way may run more than once: named more than once, or
// outside a call, or in a loop.
func (f *getoptsOptindFile) chain(name string) (calls []getoptsOptindRef, fresh, ok bool) {
	seen := map[string]bool{}
	for {
		refs := f.refs[name]
		if seen[name] || len(refs) != 1 || !refs[0].call || refs[0].inLoop {
			return nil, false, false
		}
		seen[name] = true
		calls = append(calls, refs[0])
		scope := refs[0].scope
		switch {
		case scope == nil:
			return calls, false, true
		case f.resets[scope]:
			return calls, true, true
		case scope.Name == nil:
			return nil, false, false
		}
		name = scope.Name.Value
	}
}

// getoptsOptindInSequence reports whether two chains of calls meet in one
// list of commands, with one call after the other: a -v; b -v. Calls in
// two branches of a case or an if, or one call that runs either function
// ("cmd_$1"), are not in sequence.
func getoptsOptindInSequence(a, b []getoptsOptindRef) bool {
	for _, x := range a {
		for _, y := range b {
			if x.list == y.list && x.stmt != y.stmt {
				return true
			}
		}
	}
	return false
}

// getoptsOptindCall returns the getopts word of a call to getopts
// (command getopts, builtin getopts), or nil.
func getoptsOptindCall(n syntax.Node) *syntax.Word {
	c, ok := n.(*syntax.CallExpr)
	if !ok {
		return nil
	}
	name, args := check.Command(c)
	switch name {
	case "getopts":
		return c.Args[len(c.Args)-len(args)-1]
	case "builtin":
		if len(args) > 0 {
			if v, _ := check.Static(args[0]); v == "getopts" {
				return args[0]
			}
		}
	}
	return nil
}

// getoptsOptindReset reports whether a node resets OPTIND: assigns it
// (OPTIND=1, (( OPTIND = 1 )), read OPTIND), declares it (local OPTIND,
// declare, typeset, export) or unsets it. local is true for a declaration
// that makes it local to the function: local, declare or typeset
// without -g.
func getoptsOptindReset(n syntax.Node) (reset, local bool) {
	switch c := n.(type) {
	case *syntax.Assign:
		return c.Name != nil && c.Name.Value == "OPTIND", false
	case *syntax.DeclClause:
		switch c.Variant.Value {
		case "local", "declare", "typeset":
		default:
			return false, false
		}
		for _, flag := range check.ReliabilityDeclFlags(c) {
			if strings.Contains(flag, "g") {
				return false, false
			}
		}
		for _, a := range c.Args {
			if a.Name != nil && a.Name.Value == "OPTIND" {
				return true, true
			}
		}
	case *syntax.BinaryArithm:
		if w, ok := c.X.(*syntax.Word); ok && check.IsArithmAssign(c.Op) && w.Lit() == "OPTIND" {
			return true, false
		}
	case *syntax.UnaryArithm:
		if w, ok := c.X.(*syntax.Word); ok && (c.Op == syntax.Inc || c.Op == syntax.Dec) && w.Lit() == "OPTIND" {
			return true, false
		}
	case *syntax.CallExpr:
		name, args := check.Command(c)
		if name == "unset" {
			for _, w := range args {
				if v, _ := check.Static(w); v == "OPTIND" {
					return true, false
				}
			}
		}
		for _, w := range check.AssignedBy(name, args) {
			if v, _ := check.Static(w); v == "OPTIND" {
				return true, false
			}
		}
	}
	return false, false
}
