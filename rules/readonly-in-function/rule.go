package readonlyinfunction

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "readonly-in-function",
		Summary:        "readonly in a function makes a global constant: the second call fails",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(readonlyInFunction)
}

// readonlyInFunction reports readonly NAME=value in a function, and
// declare -gr NAME=value: they make a global constant, which the second
// call of the function assigns again and fails on ("NAME: readonly
// variable"). In a bashx test file (*.test.sh), the cases and the hooks are
// skipped: each case runs in a subshell of its own, before_all once.
func readonlyInFunction(in *check.Inspector) {
	if !in.On("readonly-in-function") {
		return
	}
	testFile := strings.HasSuffix(in.File.Path, ".test.sh")
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		if testFile && (strings.HasPrefix(fn.Name.Value, "test_") || check.ReadonlyInFunctionHooks[fn.Name.Value]) {
			continue
		}
		readonlyInFunctionBody(in, fn)
	}
}

// readonlyInFunctionConstant is a name a function makes a global constant.
type readonlyInFunctionConstant struct {
	name    string
	command string     // readonly, declare -gr
	pos     syntax.Pos // of the command
}

// readonlyInFunctionCondition is a condition of a function: where it
// starts, the names it tests, and the code it guards, [from, to): the then
// and else of an if, the body of a loop, the branches of a case, the right
// side of && or ||. A test on its own guards nothing (from == to).
type readonlyInFunctionCondition struct {
	start, from, to uint
	names           map[string]bool
}

// readonlyInFunctionScan is what readonlyInFunctionBody reads in the body
// of a function, outside subshells.
type readonlyInFunctionScan struct {
	constants  []readonlyInFunctionConstant
	conditions []readonlyInFunctionCondition
	exits      []uint          // offsets of return and exit
	locals     map[string]uint // name → offset of its first local declaration
	globals    map[string]bool // names assigned as globals: X=1, export, readonly, declare -g
}

// readonlyInFunctionBody reports the constants a function makes global,
// unless they are guarded: by a test on the same name before them (the
// include guard, [[ -v NAME ]] || readonly NAME=…), or by a test on a global
// the function sets itself, around them or before a return (the run-once
// guard, [[ -n ${loaded:-} ]] && return; loaded=1).
func readonlyInFunctionBody(in *check.Inspector, fn *syntax.FuncDecl) {
	s := &readonlyInFunctionScan{locals: map[string]uint{}, globals: map[string]bool{}}
	check.WalkBody(fn, true, s.visit)
	flags := map[string]bool{}
	for name := range s.globals {
		if _, local := s.locals[name]; !local {
			flags[name] = true
		}
	}
	for _, k := range s.constants {
		at := k.pos.Offset()
		if local, ok := s.locals[k.name]; ok && local < at && k.command == "readonly" {
			continue // readonly on a local of the function: it ends with the call
		}
		if s.guarded(k.name, at, flags) {
			continue
		}
		in.Add("readonly-in-function", k.pos, 1, fmt.Sprintf(
			"%s in a function makes %s a global constant: the second call fails with \"readonly variable\"; use local -r, or move it to the top level",
			k.command, k.name))
	}
}

// visit reads one node of the body. Code that runs in a subshell, a
// pipeline or the background is skipped: its constants end with it.
func (s *readonlyInFunctionScan) visit(n syntax.Node) bool {
	switch c := n.(type) {
	case *syntax.Stmt:
		return !c.Background && !c.Coprocess
	case *syntax.CoprocClause:
		return false
	case *syntax.BinaryCmd:
		switch c.Op {
		case syntax.Pipe, syntax.PipeAll:
			return false
		case syntax.AndStmt, syntax.OrStmt:
			s.condition(c.X.Pos(), c.Y.Pos(), c.Y.End(), c.X)
		}
	case *syntax.IfClause:
		if len(c.Cond) > 0 {
			s.condition(c.Pos(), c.ThenPos, c.FiPos, readonlyInFunctionNodes(c.Cond)...)
		}
	case *syntax.WhileClause:
		s.condition(c.WhilePos, c.DoPos, c.DonePos, readonlyInFunctionNodes(c.Cond)...)
	case *syntax.CaseClause:
		s.condition(c.Case, c.In, c.Esac, c.Word)
	case *syntax.TestClause, *syntax.ArithmCmd:
		s.condition(n.Pos(), n.Pos(), n.Pos(), n)
	case *syntax.CallExpr:
		s.call(c)
	case *syntax.DeclClause:
		s.declaration(c)
	}
	return true
}

// condition records a condition that starts at start, tests what nodes
// mention, and guards the code from from to to.
func (s *readonlyInFunctionScan) condition(start, from, to syntax.Pos, nodes ...syntax.Node) {
	names := map[string]bool{}
	for _, n := range nodes {
		syntax.Walk(n, func(n syntax.Node) bool {
			switch x := n.(type) {
			case *syntax.ParamExp:
				if x.Param != nil {
					names[x.Param.Value] = true // $NAME, ${NAME:-}, ${NAME+x}
				}
			case *syntax.Word:
				if v, ok := check.Static(x); ok {
					name, _, _ := strings.Cut(v, "[")
					names[name] = true // -v NAME, -v 'NAME[k]', (( NAME ))
				}
			case *syntax.Assign:
				if x.Naked && x.Name != nil {
					names[x.Name.Value] = true // declare -p NAME
				}
			}
			return true
		})
	}
	s.conditions = append(s.conditions, readonlyInFunctionCondition{start.Offset(), from.Offset(), to.Offset(), names})
}

// call records plain assignments (X=1, a global), tests ([ … ], test …),
// return and exit.
func (s *readonlyInFunctionScan) call(c *syntax.CallExpr) {
	if len(c.Args) == 0 {
		for _, a := range c.Assigns {
			if a.Name != nil {
				s.globals[a.Name.Value] = true
			}
		}
		return
	}
	switch name, _ := check.Static(c.Args[0]); name {
	case "[", "test":
		s.condition(c.Pos(), c.Pos(), c.Pos(), c)
	case "return", "exit":
		s.exits = append(s.exits, c.Pos().Offset())
	}
}

// declaration records the names a declaration makes local or global, and
// the constants: readonly NAME=…, or declare, typeset or local with -g and
// -r. A name without a value (readonly NAME) is no constant: marking a
// variable read-only again does not fail.
func (s *readonlyInFunctionScan) declaration(d *syntax.DeclClause) {
	var flags []string
	for _, a := range d.Args {
		if a.Naked && a.Name == nil {
			if v, ok := check.Static(a.Value); ok && strings.HasPrefix(v, "-") {
				flags = append(flags, v)
			}
		}
	}
	letters := strings.Join(flags, "")
	if strings.ContainsAny(letters, "fFp") {
		return // functions, or a listing: declare -p NAME declares nothing
	}
	variant := d.Variant.Value
	global := variant == "readonly" || variant == "export" || strings.ContainsRune(letters, 'g')
	command := ""
	switch {
	case variant == "readonly":
		command = "readonly"
	case variant != "export" && strings.ContainsRune(letters, 'g') && strings.ContainsRune(letters, 'r'):
		command = variant + " " + strings.Join(flags, " ")
	}
	for _, a := range d.Args {
		if a.Name == nil {
			continue
		}
		if !global {
			if _, ok := s.locals[a.Name.Value]; !ok {
				s.locals[a.Name.Value] = a.Pos().Offset()
			}
			continue
		}
		s.globals[a.Name.Value] = true
		if command != "" && !a.Naked {
			s.constants = append(s.constants, readonlyInFunctionConstant{a.Name.Value, command, d.Pos()})
		}
	}
}

// guarded reports whether the constant name, assigned at offset at, is
// guarded: by a test on name that starts before it, or by a test on one
// of the flags (the globals the function sets) that guards it, or that
// returns before it.
func (s *readonlyInFunctionScan) guarded(name string, at uint, flags map[string]bool) bool {
	for _, c := range s.conditions {
		if c.start < at && c.names[name] {
			return true
		}
		if !readonlyInFunctionTestsAny(c.names, flags) {
			continue
		}
		if c.from <= at && at < c.to {
			return true
		}
		if c.to <= at && s.exitsIn(c.from, c.to) {
			return true
		}
	}
	return false
}

// exitsIn reports whether a return or an exit lies in [from, to).
func (s *readonlyInFunctionScan) exitsIn(from, to uint) bool {
	for _, at := range s.exits {
		if from <= at && at < to {
			return true
		}
	}
	return false
}

// readonlyInFunctionTestsAny reports whether a condition tests one of the
// flags.
func readonlyInFunctionTestsAny(names, flags map[string]bool) bool {
	for name := range names {
		if flags[name] {
			return true
		}
	}
	return false
}

// readonlyInFunctionNodes converts statements to nodes.
func readonlyInFunctionNodes(stmts []*syntax.Stmt) []syntax.Node {
	out := make([]syntax.Node, len(stmts))
	for i, st := range stmts {
		out[i] = st
	}
	return out
}
