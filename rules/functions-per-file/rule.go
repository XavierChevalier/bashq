package functionsperfile

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "functions-per-file",
		Summary:        "a file defines too many functions",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     30,
	})
	check.RegisterFileCheck(functionsPerFile)
}

// functionsPerFile reports the number of functions a file defines.
func functionsPerFile(in *check.Inspector) {
	if n := len(in.File.Functions); in.On("functions-per-file") {
		in.AddFile("functions-per-file", n, fmt.Sprintf("file defines %d functions", n))
	}
}
