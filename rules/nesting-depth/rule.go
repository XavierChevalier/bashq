package nestingdepth

import (
	"fmt"
	"slices"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "nesting-depth",
		Summary:        "control structures are nested too deep",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     4,
	})
	check.RegisterFileCheck(nestingDepth)
}

// nestingDepth reports, for the code outside functions and every function,
// how deep its control structures nest, on the line where they are the
// deepest.
func nestingDepth(in *check.Inspector) {
	if !in.On("nesting-depth") {
		return
	}
	for _, fn := range slices.Concat([]*metrics.Function{in.File.TopLevel}, in.File.Functions) {
		if fn.MaxNesting == 0 {
			continue // no structure, no line
		}
		in.AddFinding(check.Finding{
			Rule: "nesting-depth", Location: check.Location{Line: fn.MaxNestingLine}, Function: fn.Name,
			Value: fn.MaxNesting, Message: fmt.Sprintf("%s nests control structures %d deep", fn.Name, fn.MaxNesting),
		})
	}
}
