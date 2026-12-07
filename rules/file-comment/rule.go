package filecomment

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "file-comment",
		Summary:        "a file has no comment at the top saying what it is",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsFileComment)
}

// conventionsFileComment reports a file that does not start with a comment
// saying what it is: after the shebang, blank lines and directives
// (# shellcheck …, # vim: …), the first line must be a comment.
func conventionsFileComment(in *check.Inspector) {
	if !in.On("file-comment") {
		return
	}
	for i, line := range in.Lines {
		t := strings.TrimSpace(line)
		switch {
		case i == 0 && strings.HasPrefix(t, "#!"), t == "":
			continue
		case strings.HasPrefix(t, "#") && check.IsDirective(strings.TrimPrefix(t, "#")):
			continue
		case strings.HasPrefix(t, "#"):
			return
		}
		break
	}
	in.AddFile("file-comment", 1, "file does not start with a comment: say what it does, and how to use it")
}
