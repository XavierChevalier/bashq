package unboundedloop

import (
	"slices"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "unbounded-loop",
		Summary:        "a loop has no upper bound: while true, while :",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(unboundedLoop)
}

// unboundedLoop reports the loops that package metrics found with no upper
// bound: while true, while :.
func unboundedLoop(in *check.Inspector) {
	if !in.On("unbounded-loop") {
		return
	}
	for _, fn := range slices.Concat([]*metrics.Function{in.File.TopLevel}, in.File.Functions) {
		for _, loop := range fn.UnboundedLoops {
			in.AddFinding(check.Finding{
				Rule: "unbounded-loop", Location: check.Location{Line: loop.Line, Col: loop.Col}, Function: fn.Name, Value: 1,
				Message: "loop with no upper bound: bound it (a max count or a deadline) or assert one inside",
			})
		}
	}
}
