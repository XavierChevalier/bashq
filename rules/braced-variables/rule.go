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
	lines := map[uint][]check.Edit{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.ParamExp); ok && layoutUnbraced(c) && check.Holds(in.Src, c.Pos(), "$"+c.Param.Value) {
			start := int(c.Param.Pos().Offset())
			end := start + len(c.Param.Value)
			line := c.Pos().Line()
			lines[line] = append(lines[line], check.Edit{Start: start, End: start, Text: "{"}, check.Edit{Start: end, End: end, Text: "}"})
		}
		return !layoutArithmetic(n)
	})
	reported := map[uint]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.ParamExp); ok && layoutUnbraced(c) && !reported[c.Pos().Line()] {
			reported[c.Pos().Line()] = true
			in.Add("braced-variables", c.Pos(), 1, "$"+c.Param.Value+" has no braces: write ${"+c.Param.Value+"}")
			in.Fix(lines[c.Pos().Line()]...)
		}
		return !layoutArithmetic(n)
	})
}

func layoutUnbraced(c *syntax.ParamExp) bool {
	return c.Short && c.Param != nil && check.Identifier.MatchString(c.Param.Value)
}

func layoutArithmetic(n syntax.Node) bool {
	switch n.(type) {
	case *syntax.ArithmExp, *syntax.ArithmCmd, *syntax.LetClause, *syntax.CStyleLoop:
		return true
	}
	return false
}
