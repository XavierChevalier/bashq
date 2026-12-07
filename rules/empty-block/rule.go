package emptyblock

import (
	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "empty-block",
		Summary:        "a then, else, loop body or case branch does nothing",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(deadcodeEmptyBlock)
}

// deadcodeEmpty reports whether a block does nothing: only `:` or `true`,
// and no comment (a comment says the emptiness is deliberate).
func deadcodeEmpty(stmts []*syntax.Stmt, last []syntax.Comment) bool {
	if len(last) > 0 {
		return false
	}
	for _, s := range stmts {
		if !check.DeadcodeNoop(s) || len(s.Comments) > 0 {
			return false
		}
	}
	return true
}

// deadcodeEmptyBlock reports the then, elif, else, loop bodies and last
// case branches that do nothing.
func deadcodeEmptyBlock(in *check.Inspector) {
	if !in.On("empty-block") {
		return
	}
	report := func(pos syntax.Pos, what string) {
		fix := "remove it"
		switch what {
		case "then":
			fix = "remove it, or invert the condition"
		case "loop body":
			fix = "remove the loop, or say in a comment that it waits on its condition"
		}
		in.Add("empty-block", pos, 1, what+" does nothing: "+fix)
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if c.ThenPos.IsValid() && deadcodeEmpty(c.Then, c.ThenLast) {
				report(c.ThenPos, "then")
			}
			if e := c.Else; e != nil && !e.ThenPos.IsValid() && deadcodeEmpty(e.Then, e.ThenLast) {
				report(e.Position, "else")
			}
		case *syntax.WhileClause:
			if deadcodeEmpty(c.Do, c.DoLast) {
				report(c.WhilePos, "loop body")
			}
		case *syntax.ForClause:
			if deadcodeEmpty(c.Do, c.DoLast) {
				report(c.ForPos, "loop body")
			}
		case *syntax.CaseClause:
			// An empty branch keeps its values out of the branches after
			// it; only the last one has nothing to keep them from.
			if n := len(c.Items); n > 0 {
				item := c.Items[n-1]
				if len(item.Comments) == 0 && deadcodeEmpty(item.Stmts, item.Last) {
					report(item.Pos(), "case branch")
				}
			}
		}
		return true
	})
}
