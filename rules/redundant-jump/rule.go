package redundantjump

import (
	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "redundant-jump",
		Summary:        "a return or continue that changes nothing",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(deadcodeRedundantJump)
}

// deadcodeRedundantJump reports a return with no status as the last command
// of a function, and a continue as the last command of a loop body: both
// do what the end of the body does anyway. Not in a function that a trap
// runs: there, a return with no status returns the status from before the
// trap, not the status of the last command.
func deadcodeRedundantJump(in *check.Inspector) {
	if !in.On("redundant-jump") {
		return
	}
	handlers := deadcodeTrapHandlers(in.Tree)
	for _, fn := range check.FuncDecls(in.Tree) {
		body := check.DeadcodeBody(fn)
		if len(body) == 0 || (fn.Name != nil && handlers[fn.Name.Value]) {
			continue
		}
		last := body[len(body)-1]
		if name, args := check.DeadcodeCall(last); name == "return" && len(args) == 0 && len(body) > 1 {
			in.Add("redundant-jump", last.Pos(), 1, "return at the end of a function changes nothing: remove it")
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		var body []*syntax.Stmt
		switch c := n.(type) {
		case *syntax.WhileClause:
			body = c.Do
		case *syntax.ForClause:
			body = c.Do
		default:
			return true
		}
		if len(body) < 2 {
			return true
		}
		last := body[len(body)-1]
		if name, args := check.DeadcodeCall(last); name == "continue" {
			if v, _ := deadcodeLit(args); len(args) == 0 || v == "1" {
				in.Add("redundant-jump", last.Pos(), 1, "continue at the end of a loop changes nothing: remove it")
			}
		}
		return true
	})
}

// deadcodeTrapHandlers returns the functions that a trap of the file runs,
// and the functions they call, transitively.
func deadcodeTrapHandlers(tree *syntax.File) map[string]bool {
	decls := map[string][]*syntax.FuncDecl{}
	for _, fn := range check.FuncDecls(tree) {
		if fn.Name != nil {
			decls[fn.Name.Value] = append(decls[fn.Name.Value], fn)
		}
	}
	out := map[string]bool{}
	var queue []string
	for name := range check.ExitStatusLostTraps(tree) {
		if decls[name] != nil {
			out[name] = true
			queue = append(queue, name)
		}
	}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		for _, fn := range decls[name] {
			syntax.Walk(fn.Body, func(n syntax.Node) bool {
				if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
					if callee, _ := check.Static(c.Args[0]); decls[callee] != nil && !out[callee] {
						out[callee] = true
						queue = append(queue, callee)
					}
				}
				return true
			})
		}
	}
	return out
}

// deadcodeLit returns the static value of the first word, if any.
func deadcodeLit(words []*syntax.Word) (string, bool) {
	if len(words) == 0 {
		return "", false
	}
	return check.Static(words[0])
}
