package unsafemktemp

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "unsafe-mktemp",
		Summary:        "mktemp -u gives a name, not a file",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(unsafeMktempCheck)
}

// unsafeMktempCheck reports mktemp -u (--dry-run): it prints a name that
// is free now and creates nothing, so another process can create the file
// before the script does.
func unsafeMktempCheck(in *check.Inspector) {
	if !in.On("unsafe-mktemp") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		if name, args := check.Command(c); name == "mktemp" {
			for _, w := range args {
				v, _ := check.Static(w)
				if v == "--dry-run" || (strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "--") && strings.Contains(v, "u")) {
					in.Add("unsafe-mktemp", c.Pos(), 1, "mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory)")
					break
				}
			}
		}
		return true
	})
}
