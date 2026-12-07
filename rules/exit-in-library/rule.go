package exitinlibrary

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "exit-in-library",
		Summary:        "a library function exits the script that sourced it",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityExitInLibrary)
}

// reliabilityExitInLibrary reports exit in the functions of a library:
// called from a script that sourced it, exit ends that script, which
// cannot handle the error. In a subshell, ( … ) or $( … ), exit only ends
// the subshell and is fine.
func reliabilityExitInLibrary(in *check.Inspector) {
	if !in.On("exit-in-library") || !check.ReliabilityLibrary(in) {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		check.WalkBody(fn, true, func(n syntax.Node) bool {
			if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
				if name, _ := check.Static(c.Args[0]); name == "exit" {
					in.Add("exit-in-library", c.Pos(), 1, "exit in a library function ends the script that sourced it, which cannot handle the error: return a status instead")
				}
			}
			return true
		})
	}
}
