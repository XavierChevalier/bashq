package identicaloperands

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "identical-operands",
		Summary:        "both sides of an operator are the same",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicIdenticalOperands)
}

// logicIdenticalOperands reports an operator whose two sides are the same:
// [[ $a == $a ]] is always true, (( n - n )) always 0, a test && the same
// test is the test. A side with a command substitution or $RANDOM may
// differ and is not reported; two literals (test yes = yes) are
// constant-condition's.
func logicIdenticalOperands(in *check.Inspector) {
	if !in.On("identical-operands") {
		return
	}
	report := func(pos syntax.Pos, op string) {
		in.Add("identical-operands", pos, 1, "both sides of "+op+" are the same: one of them is probably a typo")
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.BinaryTest:
			if c.Op != syntax.TsReMatch && !check.LogicLiteralTest(c.X) && check.LogicStable(c.X) && check.LogicPrint(c.X) == check.LogicPrint(c.Y) {
				report(c.OpPos, c.Op.String())
			}
		case *syntax.BinaryArithm:
			switch c.Op {
			case syntax.Sub, syntax.Quo, syntax.Rem, syntax.Eql, syntax.Neq, syntax.Lss, syntax.Gtr,
				syntax.Leq, syntax.Geq, syntax.AndArit, syntax.OrArit, syntax.Xor, syntax.And, syntax.Or:
				if !check.LogicLiteralArithm(c.X) && check.LogicStable(c.X) && check.LogicPrint(c.X) == check.LogicPrint(c.Y) {
					report(c.OpPos, c.Op.String())
				}
			}
		case *syntax.CallExpr:
			// [ x op y ] and test x op y
			args := c.Args
			if len(args) == 0 {
				return true
			}
			name, _ := check.Static(args[0])
			switch {
			case name == "[" && len(args) == 5:
				args = args[1:4]
			case name == "test" && len(args) == 4:
				args = args[1:4]
			default:
				return true
			}
			op, _ := check.Static(args[1])
			if _, literal := check.Static(args[0]); literal {
				return true // constant-condition's
			}
			if logicTestOperators[op] && check.LogicStable(args[0]) && check.LogicPrint(args[0]) == check.LogicPrint(args[2]) {
				report(args[1].Pos(), op)
			}
		case *syntax.BinaryCmd:
			if (c.Op == syntax.AndStmt || c.Op == syntax.OrStmt) && check.LogicPureStmt(c.X) && check.LogicPureStmt(c.Y) &&
				check.LogicPrint(c.X) == check.LogicPrint(c.Y) {
				report(c.OpPos, c.Op.String())
			}
		}
		return true
	})
}

// logicTestOperators are the binary operators of [ and test.
var logicTestOperators = map[string]bool{
	"=": true, "==": true, "!=": true, "-eq": true, "-ne": true, "-lt": true, "-le": true,
	"-gt": true, "-ge": true, "-nt": true, "-ot": true, "-ef": true, "-a": true, "-o": true,
}
