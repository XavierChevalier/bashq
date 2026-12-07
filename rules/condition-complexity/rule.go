package conditioncomplexity

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "condition-complexity",
		Summary:        "a condition chains too many && and ||",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     3,
	})
	check.RegisterFileCheck(conditions)
}

// conditions counts the logical operators of every condition: the
// condition of an if, elif, while or until, with the && and || between its
// commands and those inside its tests, and every other [[ … ]] and (( … )).
func conditions(in *check.Inspector) {
	if !in.On("condition-complexity") {
		return
	}
	counted := map[syntax.Node]bool{}
	var stmtOps func(s *syntax.Stmt) int
	stmtOps = func(s *syntax.Stmt) int {
		switch c := s.Cmd.(type) {
		case *syntax.BinaryCmd:
			if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
				return 1 + stmtOps(c.X) + stmtOps(c.Y)
			}
		case *syntax.TestClause:
			counted[c] = true
			return testOps(c.X)
		case *syntax.ArithmCmd:
			counted[c] = true
			return arithmOps(c.X)
		case *syntax.CallExpr:
			// [ a -a b -o c ]
			if len(c.Args) < 3 {
				return 0
			}
			if name, _ := check.Static(c.Args[0]); name == "[" || name == "test" {
				n := 0
				for _, w := range c.Args[2:] {
					if v, _ := check.Static(w); v == "-a" || v == "-o" {
						n++
					}
				}
				return n
			}
		case *syntax.Block:
			n := 0
			for _, s := range c.Stmts {
				n += stmtOps(s)
			}
			return n
		}
		return 0
	}
	report := func(pos syntax.Pos, n int) {
		if n > 0 {
			in.Add("condition-complexity", pos, n, fmt.Sprintf("condition has %d logical operators", n))
		}
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		switch c := node.(type) {
		case *syntax.IfClause:
			n := 0
			for _, s := range c.Cond {
				n += stmtOps(s)
			}
			report(c.Position, n)
		case *syntax.WhileClause:
			n := 0
			for _, s := range c.Cond {
				n += stmtOps(s)
			}
			report(c.WhilePos, n)
		case *syntax.TestClause:
			if !counted[c] {
				report(c.Left, testOps(c.X))
			}
		case *syntax.ArithmCmd:
			if !counted[c] {
				report(c.Left, arithmOps(c.X))
			}
		}
		return true
	})
}

// testOps counts the && and || of a [[ … ]] expression.
func testOps(x syntax.TestExpr) int {
	switch t := x.(type) {
	case *syntax.BinaryTest:
		n := testOps(t.X) + testOps(t.Y)
		if t.Op == syntax.AndTest || t.Op == syntax.OrTest {
			n++
		}
		return n
	case *syntax.UnaryTest:
		return testOps(t.X)
	case *syntax.ParenTest:
		return testOps(t.X)
	}
	return 0
}

// arithmOps counts the && and || of an arithmetic expression.
func arithmOps(x syntax.ArithmExpr) int {
	switch a := x.(type) {
	case *syntax.BinaryArithm:
		n := arithmOps(a.X) + arithmOps(a.Y)
		if a.Op == syntax.AndArit || a.Op == syntax.OrArit {
			n++
		}
		return n
	case *syntax.UnaryArithm:
		return arithmOps(a.X)
	case *syntax.ParenArithm:
		return arithmOps(a.X)
	}
	return 0
}
