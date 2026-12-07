package identicalbranches

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "identical-branches",
		Summary:        "two branches of an if or a case do the same thing",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicIdenticalBranches)
}

// logicIdenticalBranches reports a branch of an if chain or a case whose
// body is the same as an earlier branch's.
func logicIdenticalBranches(in *check.Inspector) {
	if !in.On("identical-branches") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if c.Position.IsValid() && check.LogicIsElse(in.Src, c) {
				return true // visited from its chain head
			}
			seen := map[string]bool{}
			for e := c; e != nil; e = e.Else {
				if len(e.Then) == 0 {
					continue
				}
				body := check.LogicPrintStmts(e.Then)
				if seen[body] {
					in.Add("identical-branches", e.Position, 1, "this branch does the same as an earlier one: merge their conditions")
				}
				seen[body] = true
			}
		case *syntax.CaseClause:
			seen := map[string]bool{}
			for _, item := range c.Items {
				if len(item.Stmts) == 0 || item.Op != syntax.Break {
					continue // ;& and ;;& fall through: the body is not the branch
				}
				body := check.LogicPrintStmts(item.Stmts)
				if seen[body] {
					in.Add("identical-branches", item.Patterns[0].Pos(), 1, "this branch does the same as an earlier one: join their patterns (a|b)")
				}
				seen[body] = true
			}
		}
		return true
	})
}
