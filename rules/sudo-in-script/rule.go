package sudoinscript

import (
	"path"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "sudo-in-script",
		Summary:        "sudo in the middle of a script",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(sudoInScriptCheck)
}

// sudoInScriptCheck reports sudo in a script: in the middle of a run it
// asks for a password (and fails at once with no terminal, as in CI), or,
// with cached credentials, runs as root without the reader of the script
// noticing. Not reported: re-running the whole
// script as root (exec sudo "$0" "$@"), and the credential checks a
// script does up front (sudo -v, sudo -n true, sudo -k, sudo -l). A sudo
// that is an argument (ssh host sudo …) runs elsewhere and is not read.
func sudoInScriptCheck(in *check.Inspector) {
	if !in.On("sudo-in-script") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		args := c.Args
		if v, _ := check.Static(args[0]); v == "exec" || v == "command" {
			args = args[1:]
		}
		if len(args) == 0 {
			return true
		}
		if v, _ := check.Static(args[0]); path.Base(v) != "sudo" {
			return true
		}
		if sudoInScriptExempt(args[1:]) {
			return true
		}
		in.Add("sudo-in-script", c.Pos(), 1, "sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo \"$0\" \"$@\" at the top), or say which privilege it needs")
		return true
	})
}

// sudoInScriptExempt reports whether the arguments of sudo re-run the
// script itself, or only check the credentials.
func sudoInScriptExempt(args []*syntax.Word) bool {
	for i := 0; i < len(args); i++ {
		w := args[i]
		v, ok := check.Static(w)
		if ok && check.SudoValueOptions[v] {
			i++ // sudo -u app: the value is no command
			continue
		}
		if ok && strings.HasPrefix(v, "-") {
			switch v {
			case "-v", "--validate", "-k", "--reset-timestamp", "-K", "--remove-timestamp", "-l", "--list":
				return true
			}
			if v == "-n" && i+1 < len(args) {
				if next, _ := check.Static(args[i+1]); next == "true" || next == ":" {
					return true
				}
			}
			continue
		}
		// The command: the script itself?
		text := check.SecurityhostWordText(w)
		return text == `"$0"` || text == "$0" || strings.Contains(text, "BASH_SOURCE")
	}
	return false
}
