package remotedynamiccode

import (
	"path"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "remote-dynamic-code",
		Summary:        "a string built at run time runs on another host or user: ssh host \"$cmd\"",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(securitynetRemoteCode)
}

// securitynetSSHValues are the short options of ssh followed by a value.
const securitynetSSHValues = "BbcDEeFIiJLlmOopQRSWw"

// securitynetShellQuoted reports whether every expansion of a word is
// quoted for the shell that parses it again: $(printf '%q ' …) with %q as
// its only verb, or ${var@Q}. That is the fix remote-dynamic-code gives.
func securitynetShellQuoted(w *syntax.Word) bool {
	var parts []syntax.WordPart
	for _, p := range w.Parts {
		if dq, ok := p.(*syntax.DblQuoted); ok {
			parts = append(parts, dq.Parts...)
			continue
		}
		parts = append(parts, p)
	}
	for _, p := range parts {
		switch x := p.(type) {
		case *syntax.Lit, *syntax.SglQuoted:
		case *syntax.ParamExp:
			if x.Exp == nil || x.Exp.Op != syntax.OtherParamOps || x.Exp.Word == nil || x.Exp.Word.Lit() != "Q" {
				return false
			}
		case *syntax.CmdSubst:
			if len(x.Stmts) != 1 {
				return false
			}
			call, ok := x.Stmts[0].Cmd.(*syntax.CallExpr)
			if !ok || len(call.Args) < 2 {
				return false
			}
			name, _ := check.Static(call.Args[0])
			format, ok := check.Static(call.Args[1])
			if name != "printf" || !ok || !securitynetOnlyQ(format) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// securitynetOnlyQ reports whether a printf format quotes every value: it
// has %q verbs and no other (%% aside).
func securitynetOnlyQ(format string) bool {
	verbs := 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			i++
			continue
		}
		if i+1 >= len(format) || format[i+1] != 'q' {
			return false
		}
		verbs++
	}
	return verbs > 0
}

// securitynetRemoteCode reports remote-dynamic-code.
func securitynetRemoteCode(in *check.Inspector) {
	if !in.On("remote-dynamic-code") {
		return
	}
	report := func(c *syntax.CallExpr, msg string) { in.Add("remote-dynamic-code", c.Pos(), 1, msg) }
	// Options kept in a variable ("${SSH_OPTS[@]}") come before the host.
	values := check.ReliabilityOptionValues(in.Tree)
	check.SecuritynetCalls(in.Tree, func(c *syntax.CallExpr, name string, args []*syntax.Word) {
		switch name {
		case "ssh":
			for _, w := range securitynetAfterOperand(check.ReliabilityExpand(args, values), securitynetSSHValues) {
				if _, ok := check.Static(w); !ok && !securitynetShellQuoted(w) {
					report(c, "ssh runs a string built at run time on the host, whose shell parses the values again: quote them with printf %q, or pass them to a script on the host")
					return
				}
			}
		case "su":
			for i, w := range args {
				v, _ := check.Static(w)
				code := (*syntax.Word)(nil)
				switch {
				case (v == "-c" || v == "--command") && i+1 < len(args):
					code = args[i+1]
				case strings.HasPrefix(check.Prefix(w), "--command="):
					code = w
				}
				if code != nil {
					if _, ok := check.Static(code); !ok {
						report(c, "su -c runs a string built at run time as another user, whose shell parses the values again: pass them as arguments (su -c 'cmd \"$1\"' user _ \"$value\")")
					}
					return
				}
			}
		case "docker", "podman", "kubectl", "oc", "xargs", "find", "parallel":
			// The shell they run: docker exec c sh -c "…", find -exec sh -c '…'.
			for i, w := range args {
				v, _ := check.Static(w)
				if !check.Shells[path.Base(v)] {
					continue
				}
				code := check.DashC(args[i+1:])
				if code == nil {
					continue
				}
				text, isStatic := check.Static(code)
				switch {
				case !isStatic:
					report(c, name+" runs "+path.Base(v)+" -c on a string built at run time: pass the values as arguments ("+path.Base(v)+" -c '…\"$1\"…' _ \"$value\")")
					return
				case (name == "find" || name == "xargs" || name == "parallel") && strings.Contains(text, "{}"):
					report(c, name+" puts each file name inside the code of "+path.Base(v)+" -c, where a name with a quote or a ; runs as code: pass it as an argument ("+path.Base(v)+" -c '…\"$1\"…' _ {})")
					return
				}
			}
		}
	})
}

// securitynetAfterOperand returns the arguments after the first operand
// (the host of ssh), skipping the options and their values.
func securitynetAfterOperand(args []*syntax.Word, values string) []*syntax.Word {
	for i := 0; i < len(args); i++ {
		v, ok := check.Static(args[i])
		if ok && v == "--" {
			if i+1 < len(args) {
				return args[i+2:]
			}
			return nil
		}
		if !ok || !strings.HasPrefix(v, "-") || len(v) < 2 {
			return args[i+1:]
		}
		for j := 1; j < len(v); j++ {
			if strings.IndexByte(values, v[j]) >= 0 {
				if j == len(v)-1 {
					i++
				}
				break
			}
		}
	}
	return nil
}
