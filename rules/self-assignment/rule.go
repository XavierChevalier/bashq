package selfassignment

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "self-assignment",
		Summary:        "a variable is assigned its own value",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicSelfAssignment)
}

// logicSelfAssignment reports x=$x, x="${x}": the assignment changes
// nothing. local x=$x and export X=$X are not reported: they copy the value
// into a new scope, or export it.
func logicSelfAssignment(in *check.Inspector) {
	if !in.On("self-assignment") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) > 0 {
			return true
		}
		for _, a := range c.Assigns {
			if a.Name == nil || a.Append || a.Index != nil || a.Array != nil || a.Value == nil {
				continue
			}
			if check.LogicPlainExpansionOf(a.Value) == a.Name.Value {
				in.Add("self-assignment", a.Pos(), 1, a.Name.Value+" is assigned its own value: the line does nothing")
			}
		}
		return true
	})
}
