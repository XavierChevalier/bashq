package todoformat

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "todo-format",
		Summary:        "a TODO without an owner: TODO(name)",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
		DefaultPattern: `^(TODO|FIXME|XXX|HACK)\([^)]+\):`,
	})
	check.RegisterFileCheck(conventionsTodoFormat)
}

// conventionsTodoFormat reports the TODO, FIXME, XXX and HACK markers that
// do not follow the pattern, by default with an owner: TODO(alice): ….
func conventionsTodoFormat(in *check.Inspector) {
	if !in.On("todo-format") {
		return
	}
	re := in.Pattern("todo-format")
	for _, c := range check.AllComments(in.Tree) {
		for _, loc := range check.Todo.FindAllStringIndex(c.Text, -1) {
			if !re.MatchString(c.Text[loc[0]:]) {
				in.Add("todo-format", c.Hash, 1, fmt.Sprintf("%s comment does not match %s (say who owns it, TODO(name): …)", c.Text[loc[0]:loc[1]], re))
				break
			}
		}
	}
}
