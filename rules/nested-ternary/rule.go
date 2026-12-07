package nestedternary

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "nested-ternary",
		Summary:        "a ?: inside a ?:",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(complexityNestedTernaries)
}

// complexityNestedTernaries reports a ?: inside another one, in its
// condition or in either of its values (nested-ternary), once.
func complexityNestedTernaries(in *check.Inspector) {
	if !in.On("nested-ternary") {
		return
	}
	reported := map[*syntax.BinaryArithm]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		outer, ok := node.(*syntax.BinaryArithm)
		if !ok || outer.Op != syntax.TernQuest {
			return true
		}
		for _, side := range []syntax.ArithmExpr{outer.X, outer.Y} {
			syntax.Walk(side, func(n syntax.Node) bool {
				if inner, ok := n.(*syntax.BinaryArithm); ok && inner.Op == syntax.TernQuest && !reported[inner] {
					reported[inner] = true
					in.Add("nested-ternary", inner.OpPos, 1, "nested ?: operators: use an if")
				}
				return true
			})
		}
		return true
	})
}
