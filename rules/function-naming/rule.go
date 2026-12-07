package functionnaming

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "function-naming",
		Summary:        "a function name does not follow the naming convention",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultPattern: `^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$`,
	})
	check.RegisterFileCheck(functionNaming)
}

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
