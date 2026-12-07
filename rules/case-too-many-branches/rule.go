package casetoomanybranches

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "case-too-many-branches",
		Summary:        "a case has too many branches",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     30,
	})
	check.RegisterFileCheck(complexityCases)
}

// complexityCases measures every case: its number of branches
// (case-too-many-branches). A branch is one pattern list, a|b) included.
func complexityCases(in *check.Inspector) {
	if !in.On("case-too-many-branches") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		if c, ok := node.(*syntax.CaseClause); ok {
			in.Add("case-too-many-branches", c.Case, len(c.Items), fmt.Sprintf("case has %d branches", len(c.Items)))
		}
		return true
	})
}
