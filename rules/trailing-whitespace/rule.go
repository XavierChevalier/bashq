package trailingwhitespace

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "trailing-whitespace",
		Summary:        "a line ends with blanks",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(layoutTrailingWhitespace)
}

// layoutTrailingWhitespace reports lines that end with blanks, outside
// data.
func layoutTrailingWhitespace(in *check.Inspector) {
	if !in.On("trailing-whitespace") {
		return
	}
	data := check.LayoutDataLines(in)
	for i, line := range in.Lines {
		if data.EndIn[i+1] {
			continue
		}
		line = strings.TrimSuffix(line, "\r")
		if trimmed := strings.TrimRight(line, " \t"); len(trimmed) < len(line) {
			in.AddAt("trailing-whitespace", i+1, len(trimmed)+1, 1, "line ends with blanks: remove them")
		}
	}
}
