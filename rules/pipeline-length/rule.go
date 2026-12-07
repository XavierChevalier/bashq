package pipelinelength

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "pipeline-length",
		Summary:        "a pipeline has too many stages",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     5,
	})
	check.RegisterFileCheck(complexityPipelines)
}

// complexityPipelines measures every pipeline: its number of stages
// (pipeline-length), |& included.
func complexityPipelines(in *check.Inspector) {
	if !in.On("pipeline-length") {
		return
	}
	inner := map[*syntax.BinaryCmd]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		c, ok := node.(*syntax.BinaryCmd)
		if !ok || (c.Op != syntax.Pipe && c.Op != syntax.PipeAll) || inner[c] {
			return true
		}
		n := len(check.Pipeline(c, inner))
		in.Add("pipeline-length", c.Pos(), n, fmt.Sprintf("pipeline has %d stages: name the steps with functions, or do the work in one awk", n))
		return true
	})
}
