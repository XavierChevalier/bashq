package aliasinscript

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "alias-in-script",
		Summary:        "an alias in a script: use a function",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsAliasInScript)
}

// conventionsAliasInScript reports alias definitions: aliases are not
// expanded in a non-interactive script unless expand_aliases is set, take
// no arguments, and are read before the line runs. A function does the job.
func conventionsAliasInScript(in *check.Inspector) {
	if !in.On("alias-in-script") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 2 {
			return true
		}
		if name, _ := check.Static(c.Args[0]); name != "alias" {
			return true
		}
		for _, w := range c.Args[1:] {
			if v, _ := check.Static(w); strings.Contains(v, "=") {
				in.Add("alias-in-script", c.Pos(), 1, fmt.Sprintf("alias %s: a script does not expand aliases by default; define a function", strings.SplitN(v, "=", 2)[0]))
				break
			}
		}
		return true
	})
}
