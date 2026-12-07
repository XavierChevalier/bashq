package functionparameters

import (
	"fmt"
	"strconv"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "function-parameters",
		Summary:        "a function takes too many positional parameters",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     5,
	})
	check.RegisterFileCheck(parameters)
}

// parameters reports, for every function, the highest positional parameter
// it reads ($1 … $9, ${10} …): the number of arguments a caller has to get
// right, in order, with no name to help.
func parameters(in *check.Inspector) {
	if !in.On("function-parameters") {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		highest := 0
		check.WalkBody(fn, false, func(n syntax.Node) bool {
			if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil {
				if k, err := strconv.Atoi(p.Param.Value); err == nil && k > highest {
					highest = k
				}
			}
			return true
		})
		if highest == 0 {
			continue
		}
		in.AddFunc("function-parameters", &metrics.Function{Name: fn.Name.Value, Line: int(fn.Pos().Line()), EndLine: int(fn.End().Line())},
			highest, fmt.Sprintf("%s takes %d positional parameters", fn.Name.Value, highest))
	}
}
