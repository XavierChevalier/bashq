package dollarzeropath

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "dollar-zero-path",
		Summary:        "the script's directory taken from $0, wrong when the file is sourced",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(dollarZeroPathCheck)
}

// dollarZeroPathCommands are the commands that turn "$0" into a location,
// and what they give: dirname "$0", realpath "$0", readlink -f "$0".
var dollarZeroPathCommands = map[string]string{
	"dirname":   "directory",
	"realpath":  "path",
	"grealpath": "path",
	"readlink":  "path",
	"greadlink": "path",
}

// dollarZeroPathShellGuards are the variables a condition tests to tell
// bash from another shell, or a sourced file from a script: code under
// such a condition that falls back on $0 does it on purpose.
var dollarZeroPathShellGuards = []string{"BASH_SOURCE", "BASH_VERSION", "ZSH_VERSION"}

// dollarZeroPathCheck reports the uses of $0 that compute where the file
// is: dirname "$0", ${0%/*}, realpath "$0", readlink -f "$0". $0 names the
// script bash runs, not the file the code is in: in a file that is sourced,
// by a test or another script, it is the sourcing script, or bash, and the
// directory is wrong. ${BASH_SOURCE[0]} names the file itself in both
// cases. Not reported: $0 as the name of the program (messages, basename,
// ${0##*/}), re-running the script (exec "$0"), heredoc bodies, a $0 that
// is the fallback of ${BASH_SOURCE[0]:-$0} or of a condition on
// BASH_SOURCE, BASH_VERSION or ZSH_VERSION, and files whose shebang runs
// another shell than bash, which has no BASH_SOURCE.
func dollarZeroPathCheck(in *check.Inspector) {
	if !in.On("dollar-zero-path") {
		return
	}
	if len(in.Lines) > 0 {
		if shell, _ := check.ConventionsShebang(in.Lines[0]); shell != "" && shell != "bash" {
			return
		}
	}
	reported := map[*syntax.ParamExp]bool{}
	var stack []syntax.Node
	report := func(p *syntax.ParamExp, form, what, fix string) {
		if reported[p] || dollarZeroPathGuarded(in, stack, p) {
			return
		}
		reported[p] = true
		in.Add("dollar-zero-path", p.Pos(), 1, form+" gives the "+what+" of the script bash runs, not of this file: it is wrong when this file is sourced, by a test or another script; use "+fix)
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		switch x := n.(type) {
		case *syntax.Redirect:
			if x.Hdoc != nil {
				return false // a heredoc body is text, or a table of bashx
			}
		case *syntax.ParamExp:
			if x.Param != nil && x.Param.Value == "BASH_SOURCE" {
				return false // ${BASH_SOURCE[0]:-$0} falls back on purpose
			}
			if dollarZeroPathParam(x) && x.Exp != nil && x.Exp.Op == syntax.RemSmallSuffix {
				if pattern, ok := check.Static(x.Exp.Word); ok && pattern == "/*" {
					report(x, "${0%/*}", "directory", "${BASH_SOURCE[0]%/*}")
				}
			}
		case *syntax.CallExpr:
			name, args := check.Command(x)
			if what, ok := dollarZeroPathCommands[name]; ok {
				for _, w := range args {
					if p := dollarZeroPathWord(w); p != nil {
						report(p, name+` "$0"`, what, name+` "${BASH_SOURCE[0]}"`)
					}
				}
			}
		}
		stack = append(stack, n)
		return true
	})
}

// dollarZeroPathParam reports whether a parameter expansion reads $0:
// $0, ${0}, ${0%/*}, not ${#0}.
func dollarZeroPathParam(p *syntax.ParamExp) bool {
	return p.Param != nil && p.Param.Value == "0" && !p.Excl && !p.Length && !p.Width && p.Index == nil && p.Slice == nil && p.Repl == nil
}

// dollarZeroPathWord returns the expansion of a word that is $0 and
// nothing else: $0, "$0", ${0}, "${0}". Otherwise nil.
func dollarZeroPathWord(w *syntax.Word) *syntax.ParamExp {
	if len(w.Parts) != 1 {
		return nil
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok {
		if len(dq.Parts) != 1 {
			return nil
		}
		part = dq.Parts[0]
	}
	p, ok := part.(*syntax.ParamExp)
	if !ok || !dollarZeroPathParam(p) || p.Exp != nil {
		return nil
	}
	return p
}

// dollarZeroPathGuarded reports whether a use of $0 depends on a condition
// on BASH_SOURCE, BASH_VERSION or ZSH_VERSION: in an if whose condition
// tests one of them, or after one in a && or || list. The code chose $0
// for the shell, or for the run, where it is right: a script run
// directly ([[ ${BASH_SOURCE[0]} == "$0" ]] && cd "$(dirname "$0")"), or
// another shell than bash.
func dollarZeroPathGuarded(in *check.Inspector, stack []syntax.Node, p *syntax.ParamExp) bool {
	for _, n := range stack {
		switch x := n.(type) {
		case *syntax.IfClause:
			for _, s := range x.Cond {
				if dollarZeroPathTestsShell(in, s) {
					return true
				}
			}
		case *syntax.BinaryCmd:
			if (x.Op == syntax.AndStmt || x.Op == syntax.OrStmt) && p.Pos().Offset() >= x.Y.Pos().Offset() && dollarZeroPathTestsShell(in, x.X) {
				return true
			}
		}
	}
	return false
}

// dollarZeroPathTestsShell reports whether the source of a node names one
// of the variables that tell the shell or the run apart.
func dollarZeroPathTestsShell(in *check.Inspector, n syntax.Node) bool {
	start, end := n.Pos().Offset(), n.End().Offset()
	if end > uint(len(in.Src)) || start > end {
		return false
	}
	text := string(in.Src[start:end])
	for _, name := range dollarZeroPathShellGuards {
		if strings.Contains(text, name) {
			return true
		}
	}
	return false
}
