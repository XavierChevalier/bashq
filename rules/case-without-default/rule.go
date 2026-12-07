package casewithoutdefault

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "case-without-default",
		Summary:        "a case on an argument has no *) branch",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicCaseWithoutDefault)
}

// logicCaseWithoutDefault reports a case on an argument ($1, ${2}, "$@"…)
// with no catch-all item: an unexpected argument falls through silently.
// A pattern * anywhere in the case counts as the catch-all.
func logicCaseWithoutDefault(in *check.Inspector) {
	if !in.On("case-without-default") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CaseClause)
		if !ok || !logicHoldsArgument(c.Word) {
			return true
		}
		for _, item := range c.Items {
			if logicCatchAll(item) {
				return true
			}
		}
		in.Add("case-without-default", c.Case, 1, "case on an argument with no *) branch: an unexpected value passes silently; add *) with an error")
		return true
	})
}

// logicCatchAll reports whether a case item matches anything: *).
func logicCatchAll(item *syntax.CaseItem) bool {
	for _, p := range item.Patterns {
		if v, ok := check.Static(p); ok && v == "*" && p.Lit() == "*" {
			return true
		}
	}
	return false
}

// logicHoldsArgument reports whether a word expands a positional parameter.
func logicHoldsArgument(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.CmdSubst, *syntax.ProcSubst:
			return false // the case is on the command's output
		}
		if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil {
			v := p.Param.Value
			if v == "@" || v == "*" || (v != "0" && strings.Trim(v, "0123456789") == "") {
				found = true
			}
		}
		return !found
	})
	return found
}
