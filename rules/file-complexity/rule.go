package filecomplexity

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() { check.RegisterFileCheck(complexityFile) }

// complexityFile reports the cognitive complexity of a whole file, its
// functions and its top level added up (file-complexity): many simple
// functions can make a file that is hard to hold in mind.
func complexityFile(in *check.Inspector) {
	if !in.On("file-complexity") {
		return
	}
	n := in.File.Cognitive
	in.AddFile("file-complexity", n, fmt.Sprintf("file has a cognitive complexity of %d in total: split it into libraries", n))
}
