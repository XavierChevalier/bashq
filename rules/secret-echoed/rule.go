package secretechoed

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "secret-echoed",
		Summary:        "a secret is printed or logged",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetEchoed)
}

// securitynetSecretRef returns the name of the first secret variable a
// word expands ($TOKEN, ${DB_PASSWORD}), or "".
func securitynetSecretRef(w *syntax.Word) string {
	found := ""
	syntax.Walk(w, func(n syntax.Node) bool {
		p, ok := n.(*syntax.ParamExp)
		if !ok || p.Param == nil || found != "" {
			return found == ""
		}
		// ${TOKEN:+set} expands to its word, never to the value.
		if p.Exp != nil && (p.Exp.Op == syntax.AlternateUnset || p.Exp.Op == syntax.AlternateUnsetOrNull) {
			return true
		}
		if check.SecretName.MatchString(p.Param.Value) {
			found = p.Param.Value
		}
		return found == ""
	})
	return found
}

// securitynetToFile reports whether a statement writes its output to a
// file other than a log: a config or a secret file, not a screen.
func securitynetToFile(s *syntax.Stmt) bool {
	for _, r := range s.Redirs {
		if r.N != nil && r.N.Value != "1" {
			continue
		}
		switch r.Op {
		case syntax.RdrOut, syntax.AppOut, syntax.RdrClob, syntax.RdrAll, syntax.AppAll:
			target := check.Prefix(r.Word)
			if target == "/dev/stdout" || target == "/dev/stderr" || target == "/dev/tty" || strings.HasSuffix(check.SecuritynetText(r.Word), ".log") {
				return false
			}
			return true
		}
	}
	return false
}

// securitynetEchoed reports secret-echoed.
func securitynetEchoed(in *check.Inspector) {
	if !in.On("secret-echoed") {
		return
	}
	// The stages of a pipeline but the last write into the next command.
	piped := map[*syntax.Stmt]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if b, ok := n.(*syntax.BinaryCmd); ok && (b.Op == syntax.Pipe || b.Op == syntax.PipeAll) {
			piped[b.X] = true
		}
		return true
	})
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.CmdSubst); ok {
			return false // the output is captured, not printed
		}
		s, ok := n.(*syntax.Stmt)
		if !ok || piped[s] || securitynetToFile(s) {
			return true
		}
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		if name != "echo" && name != "printf" && name != "logger" {
			return true
		}
		if name == "printf" && len(args) > 0 {
			if v, _ := check.Static(args[0]); strings.HasPrefix(v, "-v") {
				return true // into a variable
			}
		}
		for _, w := range args {
			if v := securitynetSecretRef(w); v != "" {
				in.Add("secret-echoed", c.Pos(), 1, fmt.Sprintf("%s prints %s, which ends up on screens and in CI logs: print that it is set, not its value", name, v))
				break
			}
		}
		return true
	})
}
