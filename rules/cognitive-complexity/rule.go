package cognitivecomplexity

import (
	"fmt"
	"slices"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "cognitive-complexity",
		Summary:        "a function is hard to understand: too many branches, nested too deep",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     15,
	})
	check.RegisterFileCheck(cognitiveComplexity)
}

// cognitiveComplexity reports the cognitive complexity of every function,
// and of the code outside functions, which counts like a function's: a
// script with no function is not exempt.
func cognitiveComplexity(in *check.Inspector) {
	if !in.On("cognitive-complexity") {
		return
	}
	for _, fn := range slices.Concat(in.File.Functions, []*metrics.Function{in.File.TopLevel}) {
		in.AddFinding(check.Finding{
			Rule: "cognitive-complexity", Location: check.FunctionLocation(fn), Function: fn.Name,
			Value: fn.Cognitive, Message: fmt.Sprintf("%s has a cognitive complexity of %d", fn.Name, fn.Cognitive),
		})
	}
}
