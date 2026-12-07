package loopvariablemodified

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "loop-variable-modified",
		Summary:        "a for loop variable is assigned in the loop",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicLoopVariableModified)
}

// logicLoopVariableModified reports an assignment, in the body of a for
// loop, to the loop's own variable: the next iteration overwrites it, and a
// reader no longer knows which value the body works on.
func logicLoopVariableModified(in *check.Inspector) {
	if !in.On("loop-variable-modified") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		loop, ok := n.(*syntax.ForClause)
		if !ok {
			return true
		}
		iter, ok := loop.Loop.(*syntax.WordIter)
		if !ok {
			return true
		}
		name := iter.Name.Value
		report := func(pos syntax.Pos) {
			in.Add("loop-variable-modified", pos, 1, name+" is the loop variable and is assigned in the loop: use another variable")
		}
		for _, s := range loop.Do {
			syntax.Walk(s, func(n syntax.Node) bool {
				switch c := n.(type) {
				case *syntax.FuncDecl, *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
					return false
				case *syntax.DeclClause:
					// local f=…: the loop assigns that same local on the
					// next iteration, and a bare local f empties f the
					// first time. export and readonly keep the value.
					switch c.Variant.Value {
					case "local", "declare", "typeset":
					default:
						return false
					}
					for _, a := range c.Args {
						if a.Name == nil {
							if v, _ := check.Static(a.Value); strings.HasPrefix(v, "-") && strings.ContainsAny(v, "pfF") {
								return false // declare -p f, -f: no assignment
							}
						}
					}
					for _, a := range c.Args {
						if a.Name != nil && a.Name.Value == name {
							report(a.Pos())
						}
					}
					return false
				case *syntax.CallExpr:
					if len(c.Args) == 0 {
						for _, a := range c.Assigns {
							if a.Name != nil && a.Name.Value == name {
								report(a.Pos())
							}
						}
						return true
					}
					builtin, _ := check.Static(c.Args[0])
					for _, w := range check.AssignedBy(builtin, c.Args[1:]) {
						if v, _ := check.Static(w); v == name {
							report(w.Pos())
						}
					}
				case *syntax.ForClause:
					if it, ok := c.Loop.(*syntax.WordIter); ok && it.Name.Value == name {
						report(it.Name.Pos())
					}
				case *syntax.BinaryArithm:
					if w, ok := c.X.(*syntax.Word); ok && check.IsArithmAssign(c.Op) && w.Lit() == name {
						report(w.Pos())
					}
				case *syntax.UnaryArithm:
					if w, ok := c.X.(*syntax.Word); ok && (c.Op == syntax.Inc || c.Op == syntax.Dec) && w.Lit() == name {
						report(w.Pos())
					}
				}
				return true
			})
		}
		return true
	})
}
