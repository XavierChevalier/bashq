package functionsfirst

import (
	"fmt"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "functions-first",
		Summary:        "a function is defined after code that runs",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsFunctionsFirst)
}

// conventionsFunctionsFirst reports the functions defined, at the top level,
// after code that does work: a reader has to find the definitions between
// the steps, and a step that runs before a definition cannot call it.
func conventionsFunctionsFirst(in *check.Inspector) {
	if !in.On("functions-first") {
		return
	}
	var first *syntax.Stmt
	for _, s := range in.Tree.Stmts {
		fn, isFunc := s.Cmd.(*syntax.FuncDecl)
		switch {
		case isFunc && first != nil:
			in.AddFunc("functions-first", &metrics.Function{Name: fn.Name.Value, Line: int(fn.Pos().Line()), EndLine: int(fn.End().Line())}, 1,
				fmt.Sprintf("%s is defined after code that runs (line %d): define the functions first, after the constants", fn.Name.Value, first.Pos().Line()))
		case first == nil && check.ConventionsRuns(s):
			first = s
		}
	}
}
