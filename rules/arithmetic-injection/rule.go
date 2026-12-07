package arithmeticinjection

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "arithmetic-injection",
		Summary:        "an argument evaluated as arithmetic unchecked: a[$(cmd)] runs cmd",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(arithmeticInjection)
}

const arithmeticInjectionRule = "arithmetic-injection"

// arithmeticInjection reports a value from outside the script (an argument,
// $OPTARG, a line read from a file or from the input) that reaches an
// arithmetic context unchecked: (( )), $(( )), let, for (( )), the -eq … -ge
// of [[ ]], a declare -i variable, the subscript of an indexed array, the
// offset of ${s:x}. Bash expands the subscripts it finds in the value, so
// a value such as a[$(cmd)] runs cmd. A value checked to be a number
// before, in the same function, is not reported, nor are the bashx test
// functions (test_*), whose arguments are the rows of their table.
func arithmeticInjection(in *check.Inspector) {
	if !in.On(arithmeticInjectionRule) {
		return
	}
	a := arithmeticInjectionAnalyze(in)
	for _, s := range a.scopes {
		if s.trusted {
			continue
		}
		sort.SliceStable(s.uses, func(i, j int) bool { return s.uses[i].pos.Offset() < s.uses[j].pos.Offset() })
		reported := map[string]bool{}
		for _, u := range s.uses {
			if u.name == "@" || reported[u.name] || !a.tainted(s, u.name, int(u.pos.Offset())) {
				continue
			}
			reported[u.name] = true
			in.Add(arithmeticInjectionRule, u.pos, 1, arithmeticInjectionMessage(u.name, s.fn == nil))
		}
	}
}

func arithmeticInjectionMessage(name string, topLevel bool) string {
	ref := "$" + name
	if len(name) > 1 && name[0] >= '0' && name[0] <= '9' {
		ref = "${" + name + "}"
	}
	leave := "return 1"
	if topLevel {
		leave = "exit 1"
	}
	return fmt.Sprintf("%s is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ %s =~ ^[0-9]+$ ]] || %s", ref, ref, leave)
}

// What an assignment puts in a variable.
const (
	arithmeticInjectionClean  = iota // a value the script makes: a literal, $(( )), $(cmd)
	arithmeticInjectionInput         // a value from outside: read, getopts' OPTARG
	arithmeticInjectionWords         // the value of words: outside when one of them is
	arithmeticInjectionParams        // an argument of the function: for x; for x in "$@"
)

type arithmeticInjectionAssign struct {
	pos, at int // where the value is computed, where it starts to hold
	kind    int
	words   []*syntax.Word
	alias   string // the variable it copies: n="$1" copies 1
	memo    int    // 0 not computed, 1 computing, 2 clean, 3 outside
}

type arithmeticInjectionSpan struct{ from, to int }

type arithmeticInjectionUse struct {
	name string
	pos  syntax.Pos
}

type arithmeticInjectionShift struct{ at, n int } // n < 0: unknown

// arithmeticInjectionScope is a function, or the code outside functions
// (fn nil).
type arithmeticInjectionScope struct {
	fn       *syntax.FuncDecl
	name     string
	to       int  // end offset
	trusted  bool // a bashx test function: its arguments are its table
	assigns  map[string][]*arithmeticInjectionAssign
	arrays   map[string][]*arithmeticInjectionAssign // read -a, mapfile, arr=(…)
	checks   map[string][]arithmeticInjectionSpan    // where a name holds a number
	shifts   []arithmeticInjectionShift
	uses     []arithmeticInjectionUse
	ints     map[string]bool // declared -i
	locals   map[string]bool // declared without -i
	forLoops []arithmeticInjectionForLoop
}

// arithmeticInjectionForLoop is a for x in "$@": a check of x in its body
// that leaves the function checks every argument.
type arithmeticInjectionForLoop struct {
	name     string
	body, to int
}

type arithmeticInjectionCall struct {
	scope *arithmeticInjectionScope
	args  []*syntax.Word
	at    int
}

type arithmeticInjectionKey struct {
	scope *arithmeticInjectionScope
	k     int
	any   bool
}

type arithmeticInjectionFile struct {
	in          *check.Inspector
	scopes      []*arithmeticInjectionScope
	funcs       map[string][]*arithmeticInjectionScope
	calls       map[string][]arithmeticInjectionCall
	mentioned   map[string]bool // functions that may be called with anything
	leavers     map[string]bool // functions that call exit
	indexed     map[string]bool
	assoc       map[string]bool
	globalInts  map[string]bool
	statics     map[string][]string // static values of variables, for [[ x =~ $re ]]
	dynamic     map[string]bool
	library     bool
	errexit     bool
	outsideMemo map[arithmeticInjectionKey]int
}

// arithmeticInjectionBuiltinArrays are the indexed arrays bash sets.
var arithmeticInjectionBuiltinArrays = []string{"BASH_ARGC", "BASH_ARGV", "BASH_LINENO", "BASH_REMATCH", "BASH_SOURCE", "BASH_VERSINFO", "COMP_WORDS", "DIRSTACK", "FUNCNAME", "GROUPS", "PIPESTATUS"}

func arithmeticInjectionAnalyze(in *check.Inspector) *arithmeticInjectionFile {
	a := &arithmeticInjectionFile{
		in: in, funcs: map[string][]*arithmeticInjectionScope{}, calls: map[string][]arithmeticInjectionCall{},
		mentioned: map[string]bool{}, leavers: map[string]bool{}, indexed: map[string]bool{}, assoc: map[string]bool{},
		globalInts: map[string]bool{}, statics: map[string][]string{}, dynamic: map[string]bool{},
		library: check.ReliabilityLibrary(in), errexit: check.ReliabilityErrexit(in), outsideMemo: map[arithmeticInjectionKey]int{},
	}
	for _, name := range arithmeticInjectionBuiltinArrays {
		a.indexed[name] = true
	}
	top := &arithmeticInjectionScope{to: len(in.Src) + 1}
	a.scopes = append(a.scopes, top)
	tested := arithmeticInjectionTableFunctions(in.Tree)
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		name := fn.Name.Value
		s := &arithmeticInjectionScope{fn: fn, name: name, to: int(fn.End().Offset()),
			trusted: strings.HasPrefix(name, "test_") || tested[name]}
		a.scopes = append(a.scopes, s)
		a.funcs[name] = append(a.funcs[name], s)
		check.WalkBody(fn, true, func(n syntax.Node) bool {
			if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
				if v, _ := check.Static(c.Args[0]); v == "exit" {
					a.leavers[name] = true
				}
			}
			return true
		})
	}
	a.facts()
	for _, s := range a.scopes {
		if s.trusted {
			a.library = false // a bashx test file
		}
	}
	for _, s := range a.scopes {
		s.assigns = map[string][]*arithmeticInjectionAssign{}
		s.arrays = map[string][]*arithmeticInjectionAssign{}
		s.checks = map[string][]arithmeticInjectionSpan{}
		s.ints = map[string]bool{}
		s.locals = map[string]bool{}
		a.collect(s)
		// for x in "$@" whose body checks x and leaves the function when
		// the check fails: every argument is checked after the loop.
		for _, l := range s.forLoops {
			for _, sp := range s.checks[l.name] {
				if sp.from >= l.body && sp.from <= l.to && sp.to == s.to {
					s.span([]string{"@"}, l.to, s.to)
					break
				}
			}
		}
	}
	return a
}

// arithmeticInjectionTableFunctions returns the functions given a table
// with bashx's test::cases.
func arithmeticInjectionTableFunctions(tree *syntax.File) map[string]bool {
	out := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 1 {
			if v, _ := check.Static(c.Args[0]); v == "test::cases" {
				if fn, ok := check.Static(c.Args[1]); ok {
					out[fn] = true
				}
			}
		}
		return true
	})
	return out
}

// facts reads what holds for the whole file: indexed and associative
// arrays, integer globals, static values of variables, functions that may
// be called with anything (export -f, handler=fn, a dynamic trap).
func (a *arithmeticInjectionFile) facts() {
	inFunc := 0
	var stack []syntax.Node
	syntax.Walk(a.in.Tree, func(n syntax.Node) bool {
		if n == nil {
			if _, ok := stack[len(stack)-1].(*syntax.FuncDecl); ok {
				inFunc--
			}
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		switch c := n.(type) {
		case *syntax.FuncDecl:
			inFunc++
		case *syntax.DeclClause:
			flags := strings.Join(check.ReliabilityDeclFlags(c), "")
			for _, as := range c.Args {
				if as.Name == nil {
					continue
				}
				switch {
				case strings.Contains(flags, "A"):
					a.assoc[as.Name.Value] = true
				case strings.Contains(flags, "a"), as.Array != nil:
					a.indexed[as.Name.Value] = true
				case strings.Contains(flags, "i") && (inFunc == 0 || strings.Contains(flags, "g")):
					a.globalInts[as.Name.Value] = true
				}
				if strings.Contains(flags, "f") {
					a.mentioned[as.Name.Value] = true
				}
			}
		case *syntax.Assign:
			if c.Name == nil {
				break
			}
			if c.Array != nil {
				a.indexed[c.Name.Value] = true
				for _, e := range c.Array.Elems {
					a.mention(e.Value)
				}
			}
			a.mention(c.Value)
			if c.Value != nil && c.Index == nil {
				if v, ok := check.Static(c.Value); ok {
					a.statics[c.Name.Value] = append(a.statics[c.Name.Value], v)
				} else {
					a.dynamic[c.Name.Value] = true
				}
			}
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				break
			}
			name, _ := check.Static(c.Args[0])
			switch name {
			case "read":
				for _, w := range check.OptionNames(c.Args[1:], "adinNptu", "a", false) {
					if v, ok := check.Static(w); ok {
						a.indexed[v] = true
					}
				}
			case "mapfile", "readarray":
				if names := check.OptionNames(c.Args[1:], "dnOsuCc", "", true); len(names) > 0 {
					if v, ok := check.Static(names[len(names)-1]); ok {
						a.indexed[v] = true
					}
				}
			case "trap":
				// call reads a static action as code; the functions a
				// dynamic one names may be called with anything.
				if len(c.Args) < 2 {
					break
				}
				if _, ok := check.Static(c.Args[1]); !ok {
					for _, tok := range arithmeticInjectionToken.FindAllString(check.Prefix(c.Args[1]), -1) {
						a.mentioned[tok] = true
					}
				}
			}
		}
		return true
	})
}

// mention records a word that names a function without calling it, as
// the value of a variable or an array: handler=on_error, steps=(build
// test). The function may be called from there with anything.
func (a *arithmeticInjectionFile) mention(w *syntax.Word) {
	if v, ok := check.Static(w); ok && len(a.funcs[v]) > 0 {
		a.mentioned[v] = true
	}
}

var arithmeticInjectionToken = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_:.-]*`)

// walk visits the code of a scope: a function body without the functions
// it declares, or the code outside functions. visit gets nil after the
// children of a node, as with syntax.Walk.
func (a *arithmeticInjectionFile) walk(s *arithmeticInjectionScope, visit func(syntax.Node) bool) {
	if s.fn != nil {
		check.WalkBody(s.fn, false, visit)
		return
	}
	syntax.Walk(a.in.Tree, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.FuncDecl); ok {
			return false
		}
		return visit(n)
	})
}

// collect reads the assignments, the checks, the shifts, the calls and the
// arithmetic uses of a scope.
func (a *arithmeticInjectionFile) collect(s *arithmeticInjectionScope) {
	var stack []syntax.Node
	a.walk(s, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		switch c := n.(type) {
		case *syntax.CallExpr:
			a.call(s, c, stack)
		case *syntax.DeclClause:
			a.declaration(s, c)
		case *syntax.ForClause:
			a.forClause(s, c)
		case *syntax.Assign:
			if c.Name != nil && c.Array != nil {
				as := &arithmeticInjectionAssign{pos: int(c.Pos().Offset()), at: int(c.Pos().Offset()), kind: arithmeticInjectionWords}
				for _, e := range c.Array.Elems {
					as.words = append(as.words, e.Value)
				}
				s.arrays[c.Name.Value] = append(s.arrays[c.Name.Value], as)
			}
		case *syntax.BinaryArithm:
			if check.IsArithmAssign(c.Op) {
				if w, ok := c.X.(*syntax.Word); ok && check.Identifier.MatchString(w.Lit()) {
					s.assign(w.Lit(), &arithmeticInjectionAssign{pos: int(c.Pos().Offset()), at: int(c.End().Offset())})
				}
			}
		case *syntax.UnaryArithm:
			if c.Op == syntax.Inc || c.Op == syntax.Dec {
				if w, ok := c.X.(*syntax.Word); ok && check.Identifier.MatchString(w.Lit()) {
					s.assign(w.Lit(), &arithmeticInjectionAssign{pos: int(c.Pos().Offset()), at: int(c.End().Offset())})
				}
			}
		}
		a.sinks(s, n)
		a.checkNode(s, n, stack)
		stack = append(stack, n)
		return true
	})
}

// assign records an assignment of a scope.
func (s *arithmeticInjectionScope) assign(name string, as *arithmeticInjectionAssign) {
	s.assigns[name] = append(s.assigns[name], as)
}

// span records that names hold numbers from one offset to another.
func (s *arithmeticInjectionScope) span(names []string, from, to int) {
	for _, name := range names {
		s.checks[name] = append(s.checks[name], arithmeticInjectionSpan{from, to})
	}
}

// call reads a command: read, getopts, printf -v, shift, unset, a call of
// a function of the file, an assignment.
func (a *arithmeticInjectionFile) call(s *arithmeticInjectionScope, c *syntax.CallExpr, stack []syntax.Node) {
	at := int(c.Pos().Offset())
	if len(c.Args) == 0 {
		for _, as := range c.Assigns {
			if as.Name == nil || as.Index != nil || as.Array != nil || as.Value == nil {
				continue
			}
			if s.intVar(a, as.Name.Value) {
				s.assign(as.Name.Value, &arithmeticInjectionAssign{pos: at, at: at})
				continue
			}
			s.assign(as.Name.Value, &arithmeticInjectionAssign{pos: at, at: at, kind: arithmeticInjectionWords,
				words: []*syntax.Word{as.Value}, alias: arithmeticInjectionPlainName(as.Value)})
		}
		return
	}
	name, _ := check.Static(c.Args[0])
	args := c.Args[1:]
	switch name {
	case "read":
		a.read(s, c, stack)
	case "getopts":
		s.assign("OPTARG", &arithmeticInjectionAssign{pos: at, at: at, kind: arithmeticInjectionInput})
		if len(args) >= 2 {
			if v, ok := check.Static(args[1]); ok {
				s.assign(v, &arithmeticInjectionAssign{pos: at, at: at})
			}
		}
	case "printf", "unset":
		// printf -v n '%d' "$n" leaves a number, or nothing; unset empties.
		targets := check.OptionNames(args, "v", "v", false)
		if name == "unset" {
			targets = args
		}
		for _, w := range targets {
			if v, ok := check.Static(w); ok {
				s.assign(v, &arithmeticInjectionAssign{pos: at, at: at})
			}
		}
	case "mapfile", "readarray":
		array := "MAPFILE"
		if names := check.OptionNames(args, "dnOsuCc", "", true); len(names) > 0 {
			array, _ = check.Static(names[len(names)-1])
		}
		as := &arithmeticInjectionAssign{pos: at, at: at, kind: arithmeticInjectionInput}
		if len(check.OptionNames(args, "dnOsuCc", "u", false)) == 0 {
			as.kind, as.words = arithmeticInjectionReadInput(stack)
		}
		s.arrays[array] = append(s.arrays[array], as)
	case "shift":
		n := 1
		if len(args) > 0 {
			v, _ := check.Static(args[0])
			var err error
			if n, err = strconv.Atoi(v); err != nil {
				n = -1
			}
		}
		for _, p := range stack {
			switch p.(type) {
			case *syntax.WhileClause, *syntax.ForClause:
				n = -1
			}
		}
		s.shifts = append(s.shifts, arithmeticInjectionShift{at, n})
	case "trap":
		// trap 'cleanup $?' EXIT calls cleanup with $?.
		if len(args) == 0 {
			break
		}
		action, ok := check.Static(args[0])
		if !ok {
			break
		}
		code, err := syntax.NewParser().Parse(strings.NewReader(action), "")
		if err != nil {
			break
		}
		syntax.Walk(code, func(n syntax.Node) bool {
			if inner, ok := n.(*syntax.CallExpr); ok && len(inner.Args) > 0 {
				if fn, _ := check.Static(inner.Args[0]); len(a.funcs[fn]) > 0 {
					a.calls[fn] = append(a.calls[fn], arithmeticInjectionCall{s, inner.Args[1:], at})
				}
			}
			return true
		})
		return
	}
	if len(a.funcs[name]) > 0 {
		a.calls[name] = append(a.calls[name], arithmeticInjectionCall{s, args, at})
	}
	// retry 3 fetch "$url": a function given to another command, which
	// calls it with the arguments that follow.
	for i, w := range args {
		if v, ok := check.Static(w); ok && len(a.funcs[v]) > 0 {
			a.calls[v] = append(a.calls[v], arithmeticInjectionCall{s, args[i+1:], at})
			break
		}
	}
}

// read records the variables read fills: from outside, unless the input
// is the output of a command (cmd | read, < <(cmd)), a here-document, or
// one or two characters (read -n 1).
func (a *arithmeticInjectionFile) read(s *arithmeticInjectionScope, c *syntax.CallExpr, stack []syntax.Node) {
	at := int(c.Pos().Offset())
	args := c.Args[1:]
	as := &arithmeticInjectionAssign{pos: at, at: at, kind: arithmeticInjectionInput}
	array, fd := "", false
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if !ok || v == "--" || len(v) < 2 || v[0] != '-' {
			break
		}
		for j := 1; j < len(v); j++ {
			if !strings.ContainsRune("adinNptu", rune(v[j])) {
				continue
			}
			value := v[j+1:]
			if value == "" && i+1 < len(args) {
				i++
				value, _ = check.Static(args[i])
			}
			switch v[j] {
			case 'n', 'N':
				if k, err := strconv.Atoi(value); err == nil && k <= 5 {
					as.kind = arithmeticInjectionClean
				}
			case 'a':
				array = value
			case 'u':
				fd = true
			}
			break
		}
	}
	if as.kind == arithmeticInjectionInput && !fd {
		as.kind, as.words = arithmeticInjectionReadInput(stack)
	}
	if array != "" {
		s.arrays[array] = append(s.arrays[array], as)
	}
	names := check.OptionNames(args, "adinNptu", "", true)
	if len(names) == 0 && array == "" {
		s.assign("REPLY", as)
	}
	for _, w := range names {
		if v, ok := check.Static(w); ok {
			s.assign(v, as)
		}
	}
}

// arithmeticInjectionReadInput tells where a read reads from: its
// redirections, or those of the while loop it is the condition of. stack
// holds the ancestors of the read.
func arithmeticInjectionReadInput(stack []syntax.Node) (int, []*syntax.Word) {
	i := len(stack) - 1
	if i < 0 {
		return arithmeticInjectionInput, nil
	}
	st, ok := stack[i].(*syntax.Stmt)
	for ok {
		var in *syntax.Redirect
		for _, r := range st.Redirs {
			if r.N != nil && r.N.Value != "0" {
				continue
			}
			switch r.Op {
			case syntax.RdrIn, syntax.RdrInOut, syntax.DplIn, syntax.Hdoc, syntax.DashHdoc, syntax.WordHdoc:
				in = r
			}
		}
		if in != nil {
			switch in.Op {
			case syntax.RdrIn:
				for _, p := range in.Word.Parts {
					if _, sub := p.(*syntax.ProcSubst); sub {
						return arithmeticInjectionClean, nil
					}
				}
			case syntax.WordHdoc:
				return arithmeticInjectionWords, []*syntax.Word{in.Word}
			case syntax.Hdoc, syntax.DashHdoc:
				return arithmeticInjectionWords, []*syntax.Word{in.Hdoc}
			}
			return arithmeticInjectionInput, nil
		}
		if i -= 1; i < 0 {
			break
		}
		switch p := stack[i].(type) {
		case *syntax.BinaryCmd:
			if (p.Op == syntax.Pipe || p.Op == syntax.PipeAll) && p.Y == st {
				return arithmeticInjectionClean, nil // the output of a command
			}
		case *syntax.WhileClause:
			if !arithmeticInjectionHolds(p.Cond, st) {
				return arithmeticInjectionInput, nil
			}
		default:
			return arithmeticInjectionInput, nil
		}
		if i -= 1; i < 0 {
			break
		}
		st, ok = stack[i].(*syntax.Stmt)
	}
	return arithmeticInjectionInput, nil
}

func arithmeticInjectionHolds(list []*syntax.Stmt, st *syntax.Stmt) bool {
	for _, x := range list {
		if x == st {
			return true
		}
	}
	return false
}

// declaration reads local, declare, typeset, export, readonly.
func (a *arithmeticInjectionFile) declaration(s *arithmeticInjectionScope, c *syntax.DeclClause) {
	flags := strings.Join(check.ReliabilityDeclFlags(c), "")
	integer := strings.Contains(flags, "i")
	resets := c.Variant.Value == "local" || (s.fn != nil && (c.Variant.Value == "declare" || c.Variant.Value == "typeset") && !strings.Contains(flags, "g"))
	for _, as := range c.Args {
		if as.Name == nil || as.Index != nil || as.Array != nil {
			continue
		}
		name := as.Name.Value
		if s.fn != nil && resets {
			if integer {
				s.ints[name] = true
			} else {
				s.locals[name] = true
			}
		}
		at := int(as.Pos().Offset())
		switch {
		case as.Value == nil && resets:
			s.assign(name, &arithmeticInjectionAssign{pos: at, at: at})
		case as.Value == nil:
		case integer || s.intVar(a, name):
			s.assign(name, &arithmeticInjectionAssign{pos: at, at: at})
		default:
			s.assign(name, &arithmeticInjectionAssign{pos: at, at: at, kind: arithmeticInjectionWords,
				words: []*syntax.Word{as.Value}, alias: arithmeticInjectionPlainName(as.Value)})
		}
	}
}

// intVar reports whether a name is an integer variable in a scope:
// declared -i there, or a global declared -i and not made local.
func (s *arithmeticInjectionScope) intVar(a *arithmeticInjectionFile, name string) bool {
	return s.ints[name] || (a.globalInts[name] && !s.locals[name])
}

// forClause reads the variable of a for loop: an argument of the function
// with for x, for x in "$@".
func (a *arithmeticInjectionFile) forClause(s *arithmeticInjectionScope, c *syntax.ForClause) {
	iter, ok := c.Loop.(*syntax.WordIter)
	if !ok || c.Select {
		return
	}
	at := int(iter.Pos().Offset())
	as := &arithmeticInjectionAssign{pos: at, at: at, kind: arithmeticInjectionWords, words: iter.Items}
	params := !iter.InPos.IsValid()
	if len(iter.Items) == 1 && arithmeticInjectionPlainName(iter.Items[0]) == "@" {
		params = true
	}
	if params {
		as.kind, as.words = arithmeticInjectionParams, nil
		s.forLoops = append(s.forLoops, arithmeticInjectionForLoop{iter.Name.Value, int(c.DoPos.Offset()), int(c.End().Offset())})
	}
	s.assign(iter.Name.Value, as)
}

// sinks records the names a node evaluates as arithmetic.
func (a *arithmeticInjectionFile) sinks(s *arithmeticInjectionScope, n syntax.Node) {
	switch c := n.(type) {
	case *syntax.ArithmCmd:
		a.arith(s, c.X)
	case *syntax.ArithmExp:
		a.arith(s, c.X)
	case *syntax.CStyleLoop:
		a.arith(s, c.Init)
		a.arith(s, c.Cond)
		a.arith(s, c.Post)
	case *syntax.LetClause:
		for _, x := range c.Exprs {
			a.arith(s, x)
		}
	case *syntax.ParamExp:
		if c.Slice != nil {
			a.arith(s, c.Slice.Offset)
			a.arith(s, c.Slice.Length)
		}
		if c.Index != nil && c.Param != nil && a.isIndexed(c.Param.Value) {
			a.arith(s, c.Index)
		}
	case *syntax.Assign:
		if c.Name == nil || !a.isIndexed(c.Name.Value) {
			break
		}
		if c.Index != nil {
			a.arith(s, c.Index)
		}
		if c.Array != nil {
			for _, e := range c.Array.Elems {
				if e.Index != nil {
					a.arith(s, e.Index)
				}
			}
		}
	case *syntax.BinaryTest:
		switch c.Op {
		case syntax.TsEql, syntax.TsNeq, syntax.TsLss, syntax.TsLeq, syntax.TsGtr, syntax.TsGeq:
			for _, x := range []syntax.TestExpr{c.X, c.Y} {
				if w, ok := x.(*syntax.Word); ok {
					a.arith(s, w)
				}
			}
		}
	case *syntax.DeclClause:
		flags := strings.Join(check.ReliabilityDeclFlags(c), "")
		if !strings.Contains(flags, "i") {
			break
		}
		for _, as := range c.Args {
			if as.Name != nil && as.Value != nil && as.Array == nil {
				a.arith(s, as.Value)
			}
		}
	case *syntax.CallExpr:
		if len(c.Args) > 0 {
			break
		}
		for _, as := range c.Assigns {
			if as.Name != nil && as.Value != nil && as.Index == nil && s.intVar(a, as.Name.Value) {
				a.arith(s, as.Value)
			}
		}
	}
}

func (a *arithmeticInjectionFile) isIndexed(name string) bool {
	return a.indexed[name] && !a.assoc[name]
}

// arith records the names an arithmetic expression evaluates: $x, bare x.
// Subscripts and nested expansions are visited on their own.
func (a *arithmeticInjectionFile) arith(s *arithmeticInjectionScope, x syntax.ArithmExpr) {
	switch e := x.(type) {
	case *syntax.BinaryArithm:
		if e.Op != syntax.Assgn {
			a.arith(s, e.X) // n += 1 reads n; n = 1 does not
		}
		a.arith(s, e.Y)
	case *syntax.UnaryArithm:
		a.arith(s, e.X)
	case *syntax.ParenArithm:
		a.arith(s, e.X)
	case *syntax.Word:
		if e == nil {
			return
		}
		if lit := e.Lit(); check.Identifier.MatchString(lit) {
			s.uses = append(s.uses, arithmeticInjectionUse{lit, e.Pos()})
			return
		}
		a.arithParts(s, e.Parts)
	}
}

func (a *arithmeticInjectionFile) arithParts(s *arithmeticInjectionScope, parts []syntax.WordPart) {
	for _, part := range parts {
		switch p := part.(type) {
		case *syntax.ParamExp:
			if name := arithmeticInjectionValueOf(p); name != "" {
				s.uses = append(s.uses, arithmeticInjectionUse{name, p.Pos()})
			}
		case *syntax.DblQuoted:
			a.arithParts(s, p.Parts)
		}
	}
}

// arithmeticInjectionValueOf returns the variable whose value an expansion
// gives, as it is or nearly ($1, ${n:-0}, ${n#+}), "@" for the arguments,
// or "" (${#n}, ${n//[^0-9]/}, ${!n}, ${a[i]}).
func arithmeticInjectionValueOf(p *syntax.ParamExp) string {
	if p.Param == nil || p.Excl || p.Length || p.Width || p.IsSet || p.Repl != nil || p.Index != nil || p.Names != 0 || p.NestedParam != nil {
		return ""
	}
	name := p.Param.Value
	if name == "@" || name == "*" {
		return "@"
	}
	if p.Slice != nil {
		return ""
	}
	if p.Exp != nil {
		switch p.Exp.Op {
		case syntax.DefaultUnset, syntax.DefaultUnsetOrNull, syntax.ErrorUnset, syntax.ErrorUnsetOrNull,
			syntax.AssignUnset, syntax.AssignUnsetOrNull, syntax.RemSmallSuffix, syntax.RemLargeSuffix,
			syntax.RemSmallPrefix, syntax.RemLargePrefix, syntax.UpperFirst, syntax.UpperAll, syntax.LowerFirst, syntax.LowerAll:
		default:
			return ""
		}
	}
	if k, err := strconv.Atoi(name); err == nil {
		if k == 0 {
			return ""
		}
		return name
	}
	if check.Identifier.MatchString(name) {
		return name
	}
	return ""
}

// arithmeticInjectionPlainName returns the variable a word is the value
// of, "$n", "${1:-0}", or "".
func arithmeticInjectionPlainName(w *syntax.Word) string {
	if w == nil || len(w.Parts) != 1 {
		return ""
	}
	part := w.Parts[0]
	if q, ok := part.(*syntax.DblQuoted); ok {
		if len(q.Parts) != 1 {
			return ""
		}
		part = q.Parts[0]
	}
	if p, ok := part.(*syntax.ParamExp); ok {
		return arithmeticInjectionValueOf(p)
	}
	return ""
}

// arithmeticInjectionNames returns the variables whose value a word
// holds: $n, "x$1", "$@" ("@").
func arithmeticInjectionNames(w *syntax.Word) []string {
	var out []string
	var parts func([]syntax.WordPart)
	parts = func(ps []syntax.WordPart) {
		for _, part := range ps {
			switch p := part.(type) {
			case *syntax.ParamExp:
				if name := arithmeticInjectionValueOf(p); name != "" {
					out = append(out, name)
				}
			case *syntax.DblQuoted:
				parts(p.Parts)
			}
		}
	}
	if w != nil {
		parts(w.Parts)
	}
	return out
}

// checkNode records the checks a node makes: where the names it tests hold
// a number.
func (a *arithmeticInjectionFile) checkNode(s *arithmeticInjectionScope, n syntax.Node, stack []syntax.Node) {
	end := func(kind int) int {
		if kind == 2 {
			return s.to
		}
		for i := len(stack) - 1; i >= 0; i-- {
			switch l := stack[i].(type) {
			case *syntax.WhileClause:
				return int(l.DonePos.Offset())
			case *syntax.ForClause:
				return int(l.DonePos.Offset())
			}
		}
		return -1
	}
	switch c := n.(type) {
	case *syntax.BinaryCmd:
		if c.Op != syntax.AndStmt && c.Op != syntax.OrStmt {
			break
		}
		t, f := a.cond(c.X)
		if c.Op == syntax.OrStmt {
			t, f = f, t
		}
		// x && y: y runs when x holds; x || y: when it does not.
		s.span(t, int(c.Y.Pos().Offset()), int(c.Y.End().Offset()))
		if kind := a.leaves(c.Y); kind > 0 {
			s.span(f, int(c.End().Offset()), end(kind))
		}
	case *syntax.IfClause:
		if len(c.Cond) == 0 {
			break
		}
		t, f := a.cond(c.Cond[len(c.Cond)-1])
		thenTo := c.FiPos
		if c.Else != nil {
			thenTo = c.Else.Pos()
			s.span(f, int(c.Else.Pos().Offset()), int(c.FiPos.Offset()))
		}
		s.span(t, int(c.ThenPos.Offset()), int(thenTo.Offset()))
		if kind := a.listLeaves(c.Then); kind > 0 {
			s.span(f, int(c.End().Offset()), end(kind))
		}
		if c.Else != nil && len(c.Else.Cond) == 0 {
			if kind := a.listLeaves(c.Else.Then); kind > 0 {
				s.span(t, int(c.End().Offset()), end(kind))
			}
		}
	case *syntax.WhileClause:
		if len(c.Cond) == 0 {
			break
		}
		t, f := a.cond(c.Cond[len(c.Cond)-1])
		if c.Until {
			t, f = f, t
		}
		s.span(t, int(c.DoPos.Offset()), int(c.DonePos.Offset()))
		s.span(f, int(c.End().Offset()), s.to)
	case *syntax.CaseClause:
		a.caseCheck(s, c, end)
	case *syntax.Stmt:
		// With errexit, a failed test stops the script.
		if !a.errexit || c.Negated || len(stack) == 0 || !arithmeticInjectionBodyStmt(stack[len(stack)-1], c) {
			break
		}
		switch cmd := c.Cmd.(type) {
		case *syntax.TestClause:
			t, _ := a.testCond(cmd.X)
			s.span(t, int(c.End().Offset()), s.to)
		case *syntax.CallExpr:
			s.span(a.callCond(cmd, false), int(c.End().Offset()), s.to)
		}
	}
}

// arithmeticInjectionBodyStmt reports whether a statement runs as a
// command of its own, not as a condition or a side of && or ||.
func arithmeticInjectionBodyStmt(parent syntax.Node, st *syntax.Stmt) bool {
	switch p := parent.(type) {
	case *syntax.File, *syntax.Block, *syntax.CaseItem, *syntax.ForClause:
		return true
	case *syntax.IfClause:
		return arithmeticInjectionHolds(p.Then, st)
	case *syntax.WhileClause:
		return arithmeticInjectionHolds(p.Do, st)
	}
	return false
}

// caseCheck reads case $n in *[!0-9]*) return 1;; esac, and the branches
// whose patterns only match numbers: +([0-9])).
func (a *arithmeticInjectionFile) caseCheck(s *arithmeticInjectionScope, c *syntax.CaseClause, end func(int) int) {
	name := arithmeticInjectionPlainName(c.Word)
	if name == "" {
		return
	}
	names := []string{name}
	body := func(item *syntax.CaseItem) {
		if len(item.Stmts) > 0 {
			s.span(names, int(item.Stmts[0].Pos().Offset()), int(item.Stmts[len(item.Stmts)-1].End().Offset()))
		}
	}
	others := true // the earlier branches only match numbers, or leave
	for i, item := range c.Items {
		numbers, rejects, all := true, false, false
		for _, p := range item.Patterns {
			if !arithmeticInjectionGlobSafe(p) {
				numbers = false
			}
			if arithmeticInjectionGlobRejects(p) {
				rejects = true
			}
			if len(p.Parts) == 1 && p.Lit() == "*" {
				all = true
			}
		}
		kind := a.listLeaves(item.Stmts)
		if numbers {
			body(item)
		}
		if kind > 0 && (rejects || (all && others)) {
			s.span(names, int(c.End().Offset()), end(kind))
			for _, later := range c.Items[i+1:] {
				body(later)
			}
		}
		others = others && (numbers || kind > 0)
	}
}

// cond returns the names a command proves to be numbers when it succeeds,
// and those it proves when it fails.
func (a *arithmeticInjectionFile) cond(st *syntax.Stmt) (t, f []string) {
	if st == nil {
		return nil, nil
	}
	switch c := st.Cmd.(type) {
	case *syntax.TestClause:
		t, f = a.testCond(c.X)
	case *syntax.CallExpr:
		t = a.callCond(c, true)
	case *syntax.Block:
		if len(c.Stmts) > 0 {
			t, f = a.cond(c.Stmts[len(c.Stmts)-1])
		}
	case *syntax.BinaryCmd:
		tx, fx := a.cond(c.X)
		ty, fy := a.cond(c.Y)
		switch c.Op {
		case syntax.AndStmt:
			t, f = append(tx, ty...), arithmeticInjectionBoth(fx, fy)
		case syntax.OrStmt:
			t, f = arithmeticInjectionBoth(tx, ty), append(fx, fy...)
		}
	}
	if st.Negated {
		t, f = f, t
	}
	return t, f
}

func (a *arithmeticInjectionFile) testCond(x syntax.TestExpr) (t, f []string) {
	switch e := x.(type) {
	case *syntax.ParenTest:
		return a.testCond(e.X)
	case *syntax.UnaryTest:
		if e.Op == syntax.TsNot {
			t, f = a.testCond(e.X)
			return f, t
		}
	case *syntax.BinaryTest:
		switch e.Op {
		case syntax.AndTest:
			tx, fx := a.testCond(e.X)
			ty, fy := a.testCond(e.Y)
			return append(tx, ty...), arithmeticInjectionBoth(fx, fy)
		case syntax.OrTest:
			tx, fx := a.testCond(e.X)
			ty, fy := a.testCond(e.Y)
			return arithmeticInjectionBoth(tx, ty), append(fx, fy...)
		}
		x, _ := e.X.(*syntax.Word)
		y, _ := e.Y.(*syntax.Word)
		name := arithmeticInjectionPlainName(x)
		if name == "" || y == nil {
			return nil, nil
		}
		switch e.Op {
		case syntax.TsReMatch:
			if a.regexSafe(y) {
				t = []string{name}
			}
		case syntax.TsMatch, syntax.TsMatchShort, syntax.TsNoMatch:
			if arithmeticInjectionGlobSafe(y) {
				t = []string{name}
			}
			if arithmeticInjectionGlobRejects(y) {
				f = []string{name}
			}
			if e.Op == syntax.TsNoMatch {
				t, f = f, t
			}
		}
	}
	return t, f
}

var arithmeticInjectionIntFormat = regexp.MustCompile(`%[-+ 0#]*[0-9]*[diouxX]`)

// arithmeticInjectionValidator matches the words of the name of a function
// that checks its arguments: is_number, require_int, calc::_require_integers.
var arithmeticInjectionValidator = regexp.MustCompile(`^(is|int|integer|integers|num|number|numbers|numeric|digit|digits|valid|validate|check|require|assert|ensure|verify)$`)

// arithmeticInjectionValidates reports whether a command name reads like a
// check: one of its words is is, int, valid, check, require…, or it starts
// with is followed by a capital (isNumber).
func arithmeticInjectionValidates(name string) bool {
	if len(name) > 2 && strings.HasPrefix(name, "is") && name[2] >= 'A' && name[2] <= 'Z' {
		return true
	}
	for _, word := range arithmeticInjectionWordSplit.Split(strings.ToLower(name), -1) {
		if arithmeticInjectionValidator.MatchString(word) {
			return true
		}
	}
	return false
}

// callCond returns the names a command proves to be numbers when it
// succeeds: the operands of [ x -eq y ], the arguments of printf %d, of
// a validator (is_number, require_int…), and with anyFunc of any function
// of the file.
func (a *arithmeticInjectionFile) callCond(c *syntax.CallExpr, anyFunc bool) []string {
	if len(c.Args) == 0 {
		return nil
	}
	name, _ := check.Static(c.Args[0])
	var out []string
	switch {
	case name == "[" || name == "test":
		for i := 2; i+1 < len(c.Args); i++ {
			switch op, _ := check.Static(c.Args[i]); op {
			case "-eq", "-ne", "-lt", "-le", "-gt", "-ge":
				for _, w := range []*syntax.Word{c.Args[i-1], c.Args[i+1]} {
					if v := arithmeticInjectionPlainName(w); v != "" {
						out = append(out, v)
					}
				}
			}
		}
	case name == "printf":
		args := c.Args[1:]
		for len(args) > 0 {
			if v, _ := check.Static(args[0]); v == "-v" && len(args) > 1 {
				args = args[2:]
				continue
			}
			break
		}
		if len(args) > 0 && arithmeticInjectionIntFormat.MatchString(check.Prefix(args[0])) {
			for _, w := range args[1:] {
				out = append(out, arithmeticInjectionNames(w)...)
			}
		}
	case name != "" && ((anyFunc && len(a.funcs[name]) > 0) || arithmeticInjectionValidates(name)):
		for _, w := range c.Args[1:] {
			out = append(out, arithmeticInjectionNames(w)...)
		}
	}
	return out
}

func arithmeticInjectionBoth(x, y []string) []string {
	var out []string
	for _, a := range x {
		for _, b := range y {
			if a == b {
				out = append(out, a)
			}
		}
	}
	return out
}

var arithmeticInjectionDies = map[string]bool{"die": true, "fatal": true, "fail": true, "failed": true, "abort": true, "panic": true,
	"bail": true, "croak": true, "usage": true, "error": true, "err": true, "exit": true, "quit": true, "throw": true}

var arithmeticInjectionWordSplit = regexp.MustCompile(`[^A-Za-z0-9]+`)

// leaves tells whether a command leaves: 2 the function or the script
// (return, exit, die …, a function of the file that exits), 1 the
// iteration of a loop (continue, break), 0 neither.
func (a *arithmeticInjectionFile) leaves(st *syntax.Stmt) int {
	switch c := st.Cmd.(type) {
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return 0
		}
		name, _ := check.Static(c.Args[0])
		switch name {
		case "return", "exit":
			return 2
		case "continue", "break":
			return 1
		}
		if a.leavers[name] {
			return 2
		}
		for _, word := range arithmeticInjectionWordSplit.Split(strings.ToLower(name), -1) {
			if arithmeticInjectionDies[word] {
				return 2
			}
		}
	case *syntax.Block:
		return a.listLeaves(c.Stmts)
	case *syntax.BinaryCmd:
		if c.Op == syntax.AndStmt {
			return a.leaves(c.Y) // echo … >&2 && return 1
		}
	}
	return 0
}

func (a *arithmeticInjectionFile) listLeaves(list []*syntax.Stmt) int {
	most := 0
	for _, st := range list {
		most = max(most, a.leaves(st))
	}
	return most
}

// regexSafe reports whether a regex (the right side of =~) is anchored at
// both ends and cannot match a [: without a subscript, arithmetic runs no
// command. ^-?[0-9]+$, ^[0-9]{1,5}$, ^[a-z_]+$ are safe; ^[0-9]+ and
// ^.+$ are not. A regex in a variable ($re) is read from its static
// values.
func (a *arithmeticInjectionFile) regexSafe(w *syntax.Word) bool {
	if len(w.Parts) == 1 {
		if p, ok := w.Parts[0].(*syntax.ParamExp); ok {
			name := arithmeticInjectionValueOf(p)
			values := a.statics[name]
			if name == "" || a.dynamic[name] || len(values) == 0 {
				return false
			}
			for _, v := range values {
				if !arithmeticInjectionRegexSafe(v) {
					return false
				}
			}
			return true
		}
	}
	re, ok := arithmeticInjectionPattern(w)
	return ok && arithmeticInjectionRegexSafe(re)
}

// arithmeticInjectionPattern returns the text of a regex or a glob, quoted
// parts escaped: in [[ ]], they match literally.
func arithmeticInjectionPattern(w *syntax.Word) (string, bool) {
	var b strings.Builder
	quote := func(s string) {
		for _, r := range s {
			b.WriteByte('\\')
			b.WriteRune(r)
		}
	}
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.ExtGlob:
			b.WriteString(p.Op.String() + p.Pattern.Value + ")")
		case *syntax.SglQuoted:
			quote(p.Value)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				lit, ok := inner.(*syntax.Lit)
				if !ok {
					return "", false
				}
				quote(lit.Value)
			}
		default:
			return "", false
		}
	}
	return b.String(), true
}

func arithmeticInjectionRegexSafe(re string) bool {
	if len(re) < 2 || re[0] != '^' || re[len(re)-1] != '$' || strings.HasSuffix(re, `\$`) {
		return false
	}
	body := re[1 : len(re)-1]
	depth := 0
	for i := 0; i < len(body); i++ {
		switch body[i] {
		case '\\':
			if i++; i < len(body) && body[i] == '[' {
				return false
			}
		case '.':
			return false
		case '(':
			depth++
		case ')':
			depth--
		case '|':
			if depth == 0 {
				return false // ^a|b$ is not anchored at both ends
			}
		case '[':
			end, negated, bracket := arithmeticInjectionBracket(body, i)
			if end < 0 || negated || bracket {
				return false
			}
			i = end
		}
	}
	return depth == 0
}

// arithmeticInjectionGlobSafe reports whether a glob pattern (of [[ == ]]
// or case) can only match values without a [: +([0-9]), [0-9][0-9],
// ?(-)+([0-9]), ”. A * or ? wildcard matches anything.
func arithmeticInjectionGlobSafe(w *syntax.Word) bool {
	p, ok := arithmeticInjectionPattern(w)
	if !ok {
		return false
	}
	for i := 0; i < len(p); i++ {
		next := byte(0)
		if i+1 < len(p) {
			next = p[i+1]
		}
		switch p[i] {
		case '\\':
			if i++; next == '[' {
				return false
			}
		case '*', '?':
			if next != '(' {
				return false
			}
			i++
		case '!':
			if next == '(' {
				return false
			}
		case '[':
			end, negated, bracket := arithmeticInjectionBracket(p, i)
			if end < 0 || negated || bracket {
				return false
			}
			i = end
		}
	}
	return true
}

// arithmeticInjectionGlobRejects reports whether a glob pattern matches
// every value with a character outside a set that has no [: *[!0-9]*,
// *[^0-9]*, *[![:digit:]]*.
func arithmeticInjectionGlobRejects(w *syntax.Word) bool {
	p, ok := arithmeticInjectionPattern(w)
	if !ok || len(p) < 4 || p[0] != '*' || p[1] != '[' || p[len(p)-1] != '*' {
		return false
	}
	end, negated, bracket := arithmeticInjectionBracket(p, 1)
	return end == len(p)-2 && negated && !bracket
}

// arithmeticInjectionBracket reads the bracket expression at s[i] ('['):
// the index of its ']', whether it is negated, and whether its set may
// hold a '['. end is -1 when it is not closed.
func arithmeticInjectionBracket(s string, i int) (end int, negated, bracket bool) {
	j := i + 1
	if j < len(s) && (s[j] == '!' || s[j] == '^') {
		negated = true
		j++
	}
	if j < len(s) && s[j] == ']' {
		j++
	}
	for ; j < len(s); j++ {
		switch {
		case s[j] == ']':
			return j, negated, bracket
		case s[j] == '[' && j+1 < len(s) && strings.IndexByte(":=.", s[j+1]) >= 0:
			closing := strings.Index(s[j+2:], string(s[j+1])+"]")
			if closing < 0 {
				return -1, negated, bracket
			}
			switch class := s[j+2 : j+2+closing]; class {
			case "punct", "graph", "print", "[":
				bracket = true
			}
			j += 2 + closing + 1
		case s[j] == '[':
			bracket = true
		case j+2 < len(s) && s[j+1] == '-' && s[j+2] != ']':
			if s[j] <= '[' && '[' <= s[j+2] {
				bracket = true
			}
			j += 2
		}
	}
	return -1, negated, bracket
}

// tainted reports whether a name holds, at an offset, a value from outside
// that no check proved to be a number.
func (a *arithmeticInjectionFile) tainted(s *arithmeticInjectionScope, name string, at int) bool {
	if s.trusted {
		return false
	}
	if name == "@" {
		return a.outside(s, 1, true) && !s.checked("@", 0, at)
	}
	if k, err := strconv.Atoi(name); err == nil {
		from, outside := a.positional(s, k, at)
		return outside && !s.checked(name, from, at) && !s.checked("@", 0, at)
	}
	as := s.last(name, at)
	if as == nil || !a.assignTainted(s, as) || s.checked(name, as.at, at) {
		return false
	}
	// n="$1", then a check of $1: n holds the same value.
	if src := as.alias; src != "" {
		if _, err := strconv.Atoi(src); err == nil {
			if s.checked("@", 0, at) || (s.lastShift(at) < as.at && s.checked(src, as.at, at)) {
				return false
			}
		} else if other := s.last(src, at); (other == nil || other.at < as.at) && s.checked(src, as.at, at) {
			return false
		}
	}
	return true
}

// last returns the assignment of a name that holds at an offset.
func (s *arithmeticInjectionScope) last(name string, at int) *arithmeticInjectionAssign {
	var out *arithmeticInjectionAssign
	for _, as := range s.assigns[name] {
		if as.at < at && (out == nil || as.at >= out.at) {
			out = as
		}
	}
	return out
}

func (s *arithmeticInjectionScope) lastShift(at int) int {
	last := -1
	for _, sh := range s.shifts {
		if sh.at < at {
			last = sh.at
		}
	}
	return last
}

// checked reports whether a check of a name, made after an offset, holds
// at another.
func (s *arithmeticInjectionScope) checked(name string, from, at int) bool {
	for _, sp := range s.checks[name] {
		if sp.from >= from && sp.from <= at && at <= sp.to {
			return true
		}
	}
	return false
}

// positional tells whether the k-th argument at an offset comes from
// outside, past the shifts before it, and from where its checks count.
func (a *arithmeticInjectionFile) positional(s *arithmeticInjectionScope, k, at int) (int, bool) {
	total, unknown, last := 0, false, 0
	for _, sh := range s.shifts {
		if sh.at >= at {
			continue
		}
		last = sh.at
		if sh.n < 0 {
			unknown = true
		}
		total += sh.n
	}
	if unknown {
		return last, a.outside(s, k, true)
	}
	return last, a.outside(s, k+total, false)
}

func (a *arithmeticInjectionFile) assignTainted(s *arithmeticInjectionScope, as *arithmeticInjectionAssign) bool {
	switch as.memo {
	case 1, 2:
		return false
	case 3:
		return true
	}
	as.memo = 1
	out := false
	switch as.kind {
	case arithmeticInjectionInput:
		out = true
	case arithmeticInjectionParams:
		out = a.tainted(s, "@", as.pos)
	case arithmeticInjectionWords:
		for _, w := range as.words {
			if a.wordTainted(s, w, as.pos) {
				out = true
				break
			}
		}
	}
	as.memo = 2
	if out {
		as.memo = 3
	}
	return out
}

func (a *arithmeticInjectionFile) wordTainted(s *arithmeticInjectionScope, w *syntax.Word, at int) bool {
	for _, name := range arithmeticInjectionNames(w) {
		if a.tainted(s, name, at) {
			return true
		}
	}
	return false
}

// outside reports whether the k-th argument of a function (any argument
// from the k-th with any) may come from outside: the code outside
// functions gets the script's arguments; a function gets those of its
// callers. A function called nowhere in the file, named elsewhere than as
// a command (a callback, a trap), or public in a library, may be called
// with anything; otherwise its calls tell.
func (a *arithmeticInjectionFile) outside(s *arithmeticInjectionScope, k int, any bool) bool {
	if s.fn == nil {
		return true
	}
	if s.trusted {
		return false
	}
	key := arithmeticInjectionKey{s, k, any}
	switch a.outsideMemo[key] {
	case 1, 2:
		return false
	case 3:
		return true
	}
	a.outsideMemo[key] = 1
	out := a.mentioned[s.name] || len(a.calls[s.name]) == 0 || (a.library && arithmeticInjectionPublic(s.name))
	for _, call := range a.calls[s.name] {
		if out {
			break
		}
		out = a.callTainted(call, k, any)
	}
	a.outsideMemo[key] = 2
	if out {
		a.outsideMemo[key] = 3
	}
	return out
}

// arithmeticInjectionPublic reports whether a function of a library is
// meant to be called by the scripts that source it: not _x, not ns::_x.
func arithmeticInjectionPublic(name string) bool {
	last := name[strings.LastIndexAny(name, ":.")+1:]
	return !strings.HasPrefix(name, "_") && !strings.HasPrefix(last, "_")
}

// callTainted reports whether a call passes a value from outside as the
// k-th argument (or as any from the k-th).
func (a *arithmeticInjectionFile) callTainted(call arithmeticInjectionCall, k int, any bool) bool {
	for i, w := range call.args {
		p := i + 1
		if base, array, splat := arithmeticInjectionSplat(w); splat {
			// "$@" passes the caller's arguments from here on; "${a[@]}"
			// the values of an array.
			switch {
			case !any && k < p:
				return false
			case array != "":
				return a.arrayTainted(call.scope, array, call.at)
			case any || base < 0:
				return a.tainted(call.scope, "@", call.at)
			}
			return a.tainted(call.scope, strconv.Itoa(base+k-p), call.at)
		}
		if (p == k || (any && p > k)) && a.wordTainted(call.scope, w, call.at) {
			return true
		}
		if p >= k && !any {
			return false
		}
	}
	return false
}

// arrayTainted reports whether an array filled before an offset holds
// values from outside: read -a, mapfile, arr=("$@").
func (a *arithmeticInjectionFile) arrayTainted(s *arithmeticInjectionScope, name string, at int) bool {
	for _, as := range s.arrays[name] {
		if as.at < at && a.assignTainted(s, as) {
			return true
		}
	}
	return false
}

// arithmeticInjectionSplat reports whether a word expands to a list:
// "$@", "${@:2}" (base 2, -1 when unknown), "${a[@]}" (array a).
func arithmeticInjectionSplat(w *syntax.Word) (base int, array string, splat bool) {
	for _, part := range w.Parts {
		var p *syntax.ParamExp
		switch x := part.(type) {
		case *syntax.ParamExp:
			p = x
		case *syntax.DblQuoted:
			if len(x.Parts) == 1 {
				p, _ = x.Parts[0].(*syntax.ParamExp)
			}
		}
		if p == nil || p.Param == nil || p.Length || p.Excl {
			continue
		}
		if p.Param.Value == "@" || p.Param.Value == "*" {
			base = 1
			if p.Slice != nil {
				base = -1
				if o, ok := p.Slice.Offset.(*syntax.Word); ok {
					if n, err := strconv.Atoi(o.Lit()); err == nil && p.Slice.Length == nil {
						base = n
					}
				}
			}
			return base, "", true
		}
		if l, ok := p.Index.(*syntax.Word); ok && (l.Lit() == "@" || l.Lit() == "*") {
			return 0, p.Param.Value, true
		}
	}
	return 0, "", false
}
