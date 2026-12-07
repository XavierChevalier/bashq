package bracedvariables

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "braced-variables",
		Summary:        "an expansion without braces: $var instead of ${var}",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: false,
	})
	check.RegisterFileCheck(layoutBracedVariables)
}

// layoutBracedVariables reports expansions of named variables without
// braces, $var instead of ${var}, as Google's shell style guide asks:
// "${var}_suffix" cannot be misread as $var_suffix. Positional and special
// parameters ($1, $@, $#, $?, $$, $!) stay unbraced, and so does
// arithmetic, where variables need no $ at all. One finding per line, at
// its first unbraced expansion.
func layoutBracedVariables(in *check.Inspector) {
	if !in.On("braced-variables") {
		return
	}
	reported := map[uint]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ArithmExp, *syntax.ArithmCmd, *syntax.LetClause, *syntax.CStyleLoop:
			return false
		case *syntax.ParamExp:
			if !c.Short || c.Param == nil || !check.Identifier.MatchString(c.Param.Value) || reported[c.Pos().Line()] {
				return true
			}
			reported[c.Pos().Line()] = true
			in.Add("braced-variables", c.Pos(), 1, "$"+c.Param.Value+" has no braces: write ${"+c.Param.Value+"}")
		}
		return true
	})
}
