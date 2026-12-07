package toomanyreturns

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "too-many-returns",
		Summary:        "a function has too many return and exit",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     5,
	})
	check.RegisterFileCheck(complexityReturns)
}

// complexityReturns counts the return and exit of every function
// (too-many-returns): each is a way out a reader has to keep in mind.
func complexityReturns(in *check.Inspector) {
	if !in.On("too-many-returns") {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		n := 0
		check.WalkBody(fn, false, func(node syntax.Node) bool {
			if c, ok := node.(*syntax.CallExpr); ok && len(c.Args) > 0 {
				if name, _ := check.Static(c.Args[0]); name == "return" || name == "exit" {
					n++
				}
			}
			return true
		})
		in.AddFunc("too-many-returns", &metrics.Function{Name: fn.Name.Value, Line: int(fn.Pos().Line()), EndLine: int(fn.End().Line())}, n, fmt.Sprintf("%s has %d return and exit statements", fn.Name.Value, n))
	}
}
