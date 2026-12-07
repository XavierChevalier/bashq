package dynamiccode

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "dynamic-code",
		Summary:        "eval or sh -c runs a string built at run time",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(dynamicCode)
}

// dynamicCode reports eval, and sh -c, bash -c…, given a string built at
// run time: whatever the variables hold, quotes and semicolons included,
// runs as code.
func dynamicCode(in *check.Inspector) {
	if !in.On("dynamic-code") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := check.Command(c)
		switch {
		case name == "eval":
			for _, w := range args {
				if _, ok := check.Static(w); !ok {
					in.Add("dynamic-code", c.Pos(), 1, "eval runs a string built at run time as code: run the command itself, with its arguments in an array")
					break
				}
			}
		case check.Shells[name]:
			if code := check.DashC(args); code != nil {
				if _, ok := check.Static(code); !ok {
					in.Add("dynamic-code", c.Pos(), 1, name+" -c runs a string built at run time as code: pass the values as arguments ("+name+" -c '…$1…' _ \"$value\")")
				}
			}
		}
		return true
	})
}
