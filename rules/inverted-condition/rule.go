package invertedcondition

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "inverted-condition",
		Summary:        "a negated comparison that has an opposite operator",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicInvertedCondition)
}

// logicOppositeTests are the [[ ]] operators that have an opposite.
var logicOppositeTests = map[syntax.BinTestOperator]string{
	syntax.TsMatch: "!=", syntax.TsMatchShort: "!=", syntax.TsNoMatch: "==",
	syntax.TsEql: "-ne", syntax.TsNeq: "-eq", syntax.TsLss: "-ge", syntax.TsGeq: "-lt",
	syntax.TsLeq: "-gt", syntax.TsGtr: "-le",
}

// logicOppositeArithm are the arithmetic comparisons and their opposite.
var logicOppositeArithm = map[syntax.BinAritOperator]string{
	syntax.Eql: "!=", syntax.Neq: "==", syntax.Lss: ">=", syntax.Geq: "<", syntax.Leq: ">", syntax.Gtr: "<=",
}

// logicInvertedCondition reports a negated comparison that has an opposite
// operator: ! [[ a != b ]] is [[ a == b ]], ! (( a < b )) is (( a >= b )).
func logicInvertedCondition(in *check.Inspector) {
	if !in.On("inverted-condition") {
		return
	}
	report := func(pos syntax.Pos, op string) {
		in.Add("inverted-condition", pos, 1, "negated comparison: use "+op+" instead of the !")
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Stmt:
			if !c.Negated {
				return true
			}
			switch x := c.Cmd.(type) {
			case *syntax.TestClause:
				if b, ok := x.X.(*syntax.BinaryTest); ok {
					if op, ok := logicOppositeTests[b.Op]; ok {
						report(c.Position, op)
					}
				}
			case *syntax.ArithmCmd:
				if b, ok := check.LogicUnparen(x.X).(*syntax.BinaryArithm); ok {
					if op, ok := logicOppositeArithm[b.Op]; ok {
						report(c.Position, op)
					}
				}
			}
		case *syntax.UnaryTest:
			if c.Op != syntax.TsNot {
				return true
			}
			x := c.X
			for {
				p, ok := x.(*syntax.ParenTest)
				if !ok {
					break
				}
				x = p.X
			}
			if b, ok := x.(*syntax.BinaryTest); ok {
				if op, ok := logicOppositeTests[b.Op]; ok {
					report(c.OpPos, op)
				}
			}
		case *syntax.UnaryArithm:
			if c.Op != syntax.Not {
				return true
			}
			if b, ok := check.LogicUnparen(c.X).(*syntax.BinaryArithm); ok {
				if op, ok := logicOppositeArithm[b.Op]; ok {
					report(c.OpPos, op)
				}
			}
		}
		return true
	})
}
