package functionnaming

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() { check.RegisterFileCheck(functionNaming) }

// functionNaming reports the functions whose name does not match the
// rule's pattern.
func functionNaming(in *check.Inspector) {
	if !in.On("function-naming") {
		return
	}
	re := in.Pattern("function-naming")
	for _, fn := range in.File.Functions {
		if fn.Name != "" && !re.MatchString(fn.Name) {
			in.AddFunc("function-naming", fn, 1, fmt.Sprintf("function name %s does not match %s", fn.Name, re))
		}
	}
}
