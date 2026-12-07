package substitutiondepth

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "substitution-depth",
		Summary:        "command substitutions nested too deep",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     2,
	})
	check.RegisterFileCheck(complexitySubstitutions)
}

// complexitySubstitutions measures how deep command and process
// substitutions nest (substitution-depth): once per outermost one, at its
// position, with the depth of its deepest branch.
func complexitySubstitutions(in *check.Inspector) {
	if !in.On("substitution-depth") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		if stmts, ok := complexitySubstStmts(node); ok {
			n := 1 + complexityDepthIn(stmts)
			in.Add("substitution-depth", node.Pos(), n, fmt.Sprintf("command substitutions nested %d deep: give the inner results a name", n))
			return false
		}
		return true
	})
}

// complexitySubstStmts returns the statements of a $( … ), ` … ` or <( … ).
func complexitySubstStmts(node syntax.Node) ([]*syntax.Stmt, bool) {
	switch c := node.(type) {
	case *syntax.CmdSubst:
		return c.Stmts, true
	case *syntax.ProcSubst:
		return c.Stmts, true
	}
	return nil, false
}

// complexityDepthIn returns how deep substitutions nest in stmts.
func complexityDepthIn(stmts []*syntax.Stmt) int {
	deepest := 0
	for _, s := range stmts {
		syntax.Walk(s, func(node syntax.Node) bool {
			if inner, ok := complexitySubstStmts(node); ok {
				deepest = max(deepest, 1+complexityDepthIn(inner))
				return false
			}
			return true
		})
	}
	return deepest
}
