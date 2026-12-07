package duplicatecondition

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "duplicate-condition",
		Summary:        "an if and elif chain tests the same condition twice",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicDuplicateCondition)
}

// logicDuplicateCondition reports an elif whose condition is the same as an
// earlier one of its chain: its branch never runs. Only conditions made of
// tests count: a command (read, shift, a function) may answer differently
// the second time.
func logicDuplicateCondition(in *check.Inspector) {
	if !in.On("duplicate-condition") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.IfClause)
		if !ok || check.LogicIsElse(in.Src, c) {
			return true
		}
		seen := map[string]bool{}
		for e := c; e != nil; e = e.Else {
			if len(e.Cond) == 0 || !logicPureCondition(e.Cond) {
				continue
			}
			cond := check.LogicPrintStmts(e.Cond)
			if seen[cond] {
				in.Add("duplicate-condition", e.Position, 1, "this condition was already tested earlier in the chain: its branch never runs")
			}
			seen[cond] = true
		}
		return true
	})
}

// logicPureCondition reports whether a condition is made of tests only
// ([[ ]], [ ], test, (( ))), joined with &&, || and !, with no command
// substitution: evaluating it twice gives the same answer.
func logicPureCondition(stmts []*syntax.Stmt) bool {
	for _, s := range stmts {
		if !check.LogicPureStmt(s) {
			return false
		}
	}
	return true
}
