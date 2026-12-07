package casebranchlength

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "case-branch-length",
		Summary:        "a branch of a case is too long",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     10,
	})
	check.RegisterFileCheck(complexityCaseBranches)
}

// complexityCaseBranches measures the length of every case branch
// (case-branch-length), in lines, from its pattern to its ;; (or to its last
// command when it has none).
func complexityCaseBranches(in *check.Inspector) {
	if !in.On("case-branch-length") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		c, ok := node.(*syntax.CaseClause)
		if !ok {
			return true
		}
		for _, item := range c.Items {
			if len(item.Patterns) == 0 {
				continue
			}
			start := item.Patterns[0].Pos()
			end := item.End()
			if item.OpPos.IsValid() {
				end = item.OpPos
			}
			n := int(end.Line()) - int(start.Line()) + 1
			in.Add("case-branch-length", start, n, fmt.Sprintf("case branch %s) is %d lines long", complexityPatterns(in, item), n))
		}
		return true
	})
}

// complexityPatterns returns the patterns of a case branch as written.
func complexityPatterns(in *check.Inspector, item *syntax.CaseItem) string {
	first, last := item.Patterns[0], item.Patterns[len(item.Patterns)-1]
	return string(in.Src[first.Pos().Offset():last.End().Offset()])
}
