package nestedcase

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "nested-case",
		Summary:        "a case inside a case",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(complexityNestedCases)
}

// complexityNestedCases reports a case in a branch of another case
// (nested-case), once, unless a function declared in between makes it the
// function's own.
func complexityNestedCases(in *check.Inspector) {
	if !in.On("nested-case") {
		return
	}
	reported := map[*syntax.CaseClause]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		outer, ok := node.(*syntax.CaseClause)
		if !ok {
			return true
		}
		for _, item := range outer.Items {
			for _, s := range item.Stmts {
				syntax.Walk(s, func(n syntax.Node) bool {
					switch inner := n.(type) {
					case *syntax.FuncDecl:
						return false
					case *syntax.CaseClause:
						if !reported[inner] {
							reported[inner] = true
							in.Add("nested-case", inner.Case, 1, "case inside a case: move the inner one to a function")
						}
						return false
					}
					return true
				})
			}
		}
		return true
	})
}
