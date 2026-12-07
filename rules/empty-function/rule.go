package emptyfunction

import (
	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "empty-function",
		Summary:        "a function does nothing",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(deadcodeEmptyFunction)
}

// deadcodeBodyComment reports whether the body of a function holds a
// comment.
func deadcodeBodyComment(fn *syntax.FuncDecl) bool {
	switch c := fn.Body.Cmd.(type) {
	case *syntax.Block:
		if len(c.Last) > 0 {
			return true
		}
	case *syntax.Subshell:
		if len(c.Last) > 0 {
			return true
		}
	}
	for _, s := range check.DeadcodeBody(fn) {
		if len(s.Comments) > 0 {
			return true
		}
	}
	return false
}

// deadcodeReturnsZero reports whether a statement is `return` or `return 0`.
func deadcodeReturnsZero(s *syntax.Stmt) bool {
	if s.Negated || s.Background || len(s.Redirs) > 0 {
		return false
	}
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Assigns) > 0 || len(c.Args) == 0 || len(c.Args) > 2 {
		return false
	}
	if name, _ := check.Static(c.Args[0]); name != "return" {
		return false
	}
	if len(c.Args) == 2 {
		v, _ := check.Static(c.Args[1])
		return v == "0"
	}
	return true
}

// deadcodeEmptyFunction reports the functions that do nothing. A comment
// in the body says why (a hook that callers override), as the message
// asks: the function is not reported.
func deadcodeEmptyFunction(in *check.Inspector) {
	if !in.On("empty-function") {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil || deadcodeBodyComment(fn) {
			continue
		}
		empty := true
		for _, s := range check.DeadcodeBody(fn) {
			if !check.DeadcodeNoop(s) && !deadcodeReturnsZero(s) {
				empty = false
			}
		}
		if empty {
			in.Add("empty-function", fn.Pos(), 1, fn.Name.Value+" does nothing: remove it, or say why in a comment")
		}
	}
}
