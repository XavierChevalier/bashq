package heredoclength

import (
	"fmt"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "heredoc-length",
		Summary:        "a heredoc is too long: make it a template file",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     50,
	})
	check.RegisterFileCheck(complexityHeredocs)
}

// complexityHeredocs measures the body of every heredoc (heredoc-length),
// in lines, at the redirection. A heredoc an interpreter reads as its
// program is embedded-program-length's.
func complexityHeredocs(in *check.Inspector) {
	if !in.On("heredoc-length") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		s, ok := node.(*syntax.Stmt)
		if !ok {
			return true
		}
		if call, ok := s.Cmd.(*syntax.CallExpr); ok && check.ComplexityStdinInterpreter(call) != "" {
			return true
		}
		for _, r := range s.Redirs {
			if r.Hdoc != nil {
				n := check.ComplexityHeredocLines(in, r)
				in.Add("heredoc-length", r.OpPos, n, fmt.Sprintf("heredoc is %d lines long: move it to a template file", n))
			}
		}
		return true
	})
}
