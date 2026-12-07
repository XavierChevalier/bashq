package todocomment

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() { check.RegisterFileCheck(todoComment) }

// todoComment reports the comments that mark unfinished work: TODO,
// FIXME, XXX, HACK.
func todoComment(in *check.Inspector) {
	if !in.On("todo-comment") {
		return
	}
	for _, c := range check.AllComments(in.Tree) {
		if m := check.Todo.FindString(c.Text); m != "" {
			in.Add("todo-comment", c.Hash, 1, fmt.Sprintf("%s comment: finish the work, or track it in an issue", m))
		}
	}
}
