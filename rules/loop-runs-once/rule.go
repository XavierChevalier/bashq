package looprunsonce

import (
	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "loop-runs-once",
		Summary:        "a loop always stops in its first iteration",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(deadcodeLoopRunsOnce)
}

// deadcodeLoopRunsOnce reports a loop whose body ends with break, return or
// exit: it never gets to a second iteration. A continue anywhere in the
// body can skip that end (the first file that matches: [[ -f $f ]] ||
// continue; …; break), so such a loop is not reported.
func deadcodeLoopRunsOnce(in *check.Inspector) {
	if !in.On("loop-runs-once") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		var body []*syntax.Stmt
		var pos syntax.Pos
		switch c := n.(type) {
		case *syntax.WhileClause:
			body, pos = c.Do, c.WhilePos
		case *syntax.ForClause:
			body, pos = c.Do, c.ForPos
		default:
			return true
		}
		if len(body) == 0 {
			return true
		}
		switch name, _ := check.DeadcodeCall(body[len(body)-1]); name {
		case "break", "return", "exit":
		default:
			return true
		}
		for _, s := range body {
			if deadcodeHasContinue(s) {
				return true
			}
		}
		in.Add("loop-runs-once", pos, 1, "loop always stops in its first iteration: remove the loop, or the "+deadcodeLastName(body)+" at its end")
		return true
	})
}

func deadcodeLastName(body []*syntax.Stmt) string {
	name, _ := check.DeadcodeCall(body[len(body)-1])
	return name
}

// deadcodeHasContinue reports whether a statement holds a continue, outside
// the functions it declares.
func deadcodeHasContinue(s *syntax.Stmt) bool {
	found := false
	syntax.Walk(s, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				if name, _ := check.Static(c.Args[0]); name == "continue" {
					found = true
				}
			}
		}
		return !found
	})
	return found
}
