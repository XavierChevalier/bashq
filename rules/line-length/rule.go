package linelength

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "line-length",
		Summary:        "a line is too wide to read without scrolling",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     100,
	})
	check.RegisterFileCheck(lineLength)
}

// lineLength reports the lines wider than the max, at the first column
// past it.
func lineLength(in *check.Inspector) {
	if !in.On("line-length") {
		return
	}
	limit := in.Max("line-length")
	for i, width := range in.File.LineWidths {
		if width > limit {
			in.AddAt("line-length", i+1, limit+1, width, fmt.Sprintf("line is %d characters long", width))
		}
	}
}
