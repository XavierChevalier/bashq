package functioncomment

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "function-comment",
		Summary:        "a long function has no comment above it",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     20,
	})
	check.RegisterFileCheck(functionComments)
}

// functionComments emits, for every function with no comment right above
// it, its length: function-comment reports those over the max.
func functionComments(in *check.Inspector) {
	if !in.On("function-comment") {
		return
	}
	own := check.OwnLineComments(in)
	for _, fn := range in.File.Functions {
		if fn.Name == "" || documented(own, fn.Line) {
			continue
		}
		in.AddFunc("function-comment", fn, fn.Lines,
			fmt.Sprintf("%s is %d lines long and has no comment above it: say what it does, its arguments and what it prints or returns", fn.Name, fn.Lines))
	}
}

// documented reports whether the lines right above line hold a comment
// that is not a directive.
func documented(own map[int]string, line int) bool {
	for l := line - 1; l > 0; l-- {
		text, ok := own[l]
		if !ok {
			return false
		}
		if !check.IsDirective(text) {
			return true
		}
	}
	return false
}
