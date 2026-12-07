package functionlength

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "function-length",
		Summary:        "a function is too long to fit on a screen",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     70,
	})
	check.RegisterFileCheck(functionLength)
}

// functionLength reports the length of every function. The code outside
// functions has none: its length is the file's (file-length).
func functionLength(in *check.Inspector) {
	if !in.On("function-length") {
		return
	}
	for _, fn := range in.File.Functions {
		in.AddFunc("function-length", fn, fn.Lines, fmt.Sprintf("%s is %d lines long", fn.Name, fn.Lines))
	}
}
