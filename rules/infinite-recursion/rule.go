package infiniterecursion

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "infinite-recursion",
		Summary:        "a function calls itself with no condition",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicInfiniteRecursion)
}

// logicInfiniteRecursion reports a function that calls itself as a
// statement of its body, not inside an if, a case, a loop or a list, with
// no return, exit or exec in the statements before: every call makes
// another one, until bash runs out of stack.
func logicInfiniteRecursion(in *check.Inspector) {
	if !in.On("infinite-recursion") {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		var body []*syntax.Stmt
		switch b := fn.Body.Cmd.(type) {
		case *syntax.Block:
			body = b.Stmts
		case *syntax.Subshell:
			body = b.Stmts
		}
		for _, s := range body {
			if call, ok := s.Cmd.(*syntax.CallExpr); ok && !s.Background && len(call.Args) > 0 {
				if name, _ := check.Static(call.Args[0]); name == fn.Name.Value {
					in.Add("infinite-recursion", s.Pos(), 1, fn.Name.Value+" calls itself on every path: it never stops; return before the call when the work is done")
					break
				}
			}
			if logicMayLeave(s) {
				break
			}
		}
	}
}

// logicMayLeave reports whether a statement holds a return, an exit or an
// exec, which may end the function before what follows.
func logicMayLeave(s *syntax.Stmt) bool {
	leaves := false
	syntax.Walk(s, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				switch name, _ := check.Static(c.Args[0]); name {
				case "return", "exit", "exec":
					leaves = true
				}
			}
		}
		return !leaves
	})
	return leaves
}
