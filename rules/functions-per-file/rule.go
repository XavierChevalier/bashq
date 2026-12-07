package functionsperfile

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() { check.RegisterFileCheck(functionsPerFile) }

// functionsPerFile reports the number of functions a file defines.
func functionsPerFile(in *check.Inspector) {
	if n := len(in.File.Functions); in.On("functions-per-file") {
		in.AddFile("functions-per-file", n, fmt.Sprintf("file defines %d functions", n))
	}
}
