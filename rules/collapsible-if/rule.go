package collapsibleif

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "collapsible-if",
		Summary:        "an if holds only another if: join their conditions",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicCollapsibleIf)
}

// logicCollapsibleIf reports an if with no elif or else whose body is only
// another if with no elif or else: if a && b says the same with one level
// of nesting less.
func logicCollapsibleIf(in *check.Inspector) {
	if !in.On("collapsible-if") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.IfClause)
		if !ok || c.Else != nil || check.LogicIsElse(in.Src, c) || len(c.Then) != 1 {
			return true
		}
		inner, ok := c.Then[0].Cmd.(*syntax.IfClause)
		if ok && inner.Else == nil && !c.Then[0].Negated && !c.Then[0].Background && len(c.Then[0].Redirs) == 0 {
			in.Add("collapsible-if", c.Position, 1, "this if only holds another if: join their conditions with &&")
		}
		return true
	})
}
