package missingreadonly

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "missing-readonly",
		Summary:        "a global assigned once and never changed is not readonly",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsMissingReadonly)
}

// conventionsMissingReadonly reports the globals of a script assigned once,
// at the top level, to a value with no expansion, and never changed
// anywhere else in the file: constants that do not say so.
func conventionsMissingReadonly(in *check.Inspector) {
	if !in.On("missing-readonly") || !strings.HasPrefix(in.Lines[0], "#!") {
		return
	}
	changes := conventionsAssignments(in.Tree)
	for _, s := range in.Tree.Stmts {
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Args) > 0 || len(s.Redirs) > 0 {
			continue
		}
		for _, a := range c.Assigns {
			if a.Append || a.Index != nil || a.Array != nil || changes[a.Name.Value] != 1 {
				continue
			}
			if _, ok := check.Static(a.Value); !ok && a.Value != nil {
				continue
			}
			in.Add("missing-readonly", a.Pos(), 1, fmt.Sprintf("%s is assigned once and never changed: declare it readonly", a.Name.Value))
		}
	}
}

// conventionsAssignments counts, per name, the places a file assigns,
// declares, exports or unsets a variable, functions included: any way its
// value or attributes can change.
func conventionsAssignments(tree *syntax.File) map[string]int {
	count := map[string]int{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			for _, a := range c.Args {
				if a.Name != nil {
					count[a.Name.Value]++
				}
			}
		case *syntax.CallExpr:
			for _, a := range c.Assigns {
				count[a.Name.Value]++
			}
			if len(c.Args) == 0 {
				return true
			}
			name, _ := check.Static(c.Args[0])
			if name == "unset" {
				for _, w := range c.Args[1:] {
					v, _ := check.Static(w)
					count[v]++
				}
			}
			for _, w := range check.AssignedBy(name, c.Args[1:]) {
				v, _ := check.Static(w)
				count[v]++
			}
		case *syntax.ForClause:
			if iter, ok := c.Loop.(*syntax.WordIter); ok {
				count[iter.Name.Value]++
			}
		case *syntax.ParamExp:
			// ${X:=default} and ${X=default} assign X.
			if c.Param != nil && c.Exp != nil && (c.Exp.Op == syntax.AssignUnsetOrNull || c.Exp.Op == syntax.AssignUnset) {
				count[c.Param.Value]++
			}
		case *syntax.BinaryArithm:
			if w, ok := c.X.(*syntax.Word); ok && check.IsArithmAssign(c.Op) {
				count[w.Lit()]++
			}
		case *syntax.UnaryArithm:
			if w, ok := c.X.(*syntax.Word); ok && (c.Op == syntax.Inc || c.Op == syntax.Dec) {
				count[w.Lit()]++
			}
		}
		return true
	})
	return count
}
