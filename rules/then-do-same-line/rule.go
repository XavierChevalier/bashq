package thendosameline

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "then-do-same-line",
		Summary:        "then or do alone on its line",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(layoutThenDoSameLine)
}

// layoutThenDoSameLine reports a then or a do on a line of its own, below
// its condition, instead of `if …; then` and `for …; do` on one line, as in
// Google's shell style guide.
func layoutThenDoSameLine(in *check.Inspector) {
	if !in.On("then-do-same-line") {
		return
	}
	check := func(keyword syntax.Pos, word string, after syntax.Node) {
		if !keyword.IsValid() || after == nil || !after.End().IsValid() {
			return
		}
		if keyword.Line() > after.End().Line() {
			in.Add("then-do-same-line", keyword, 1, word+" is alone on its line: put it after the condition, `; "+word+"`")
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if len(c.Cond) > 0 {
				check(c.ThenPos, "then", c.Cond[len(c.Cond)-1])
			}
		case *syntax.WhileClause:
			if len(c.Cond) > 0 {
				check(c.DoPos, "do", c.Cond[len(c.Cond)-1])
			}
		case *syntax.ForClause:
			if !c.Braces {
				check(c.DoPos, "do", c.Loop)
			}
		}
		return true
	})
}
