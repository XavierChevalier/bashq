package cyclomaticcomplexity

import (
	"fmt"
	"slices"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "cyclomatic-complexity",
		Summary:        "a function has too many paths to test",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: false,
		DefaultMax:     20,
	})
	check.RegisterFileCheck(cyclomaticComplexity)
}

// cyclomaticComplexity reports the cyclomatic complexity of every
// function, and of the code outside functions, which counts like a
// function's.
func cyclomaticComplexity(in *check.Inspector) {
	if !in.On("cyclomatic-complexity") {
		return
	}
	for _, fn := range slices.Concat(in.File.Functions, []*metrics.Function{in.File.TopLevel}) {
		in.AddFinding(check.Finding{
			Rule: "cyclomatic-complexity", Location: check.FunctionLocation(fn), Function: fn.Name,
			Value: fn.Cyclomatic, Message: fmt.Sprintf("%s has a cyclomatic complexity of %d", fn.Name, fn.Cyclomatic),
		})
	}
}
