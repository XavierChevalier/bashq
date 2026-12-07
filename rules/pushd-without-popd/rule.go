package pushdwithoutpopd

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "pushd-without-popd",
		Summary:        "a pushd without popd in the same function",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityPushdWithoutPopd)
}

// reliabilityPushdWithoutPopd reports, in each function and in the code
// outside functions, the pushd calls that no popd undoes: the caller is
// left in another directory, and its relative paths break. Code in a
// subshell is not counted: its directory dies with it.
func reliabilityPushdWithoutPopd(in *check.Inspector) {
	if !in.On("pushd-without-popd") {
		return
	}
	scan := func(root syntax.Node) {
		var pushds []syntax.Pos
		popds := 0
		syntax.Walk(root, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return n == root
			case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
				return false
			case *syntax.CallExpr:
				switch name, _ := check.Static(check.ReliabilityFirst(c)); name {
				case "pushd":
					pushds = append(pushds, c.Pos())
				case "popd":
					popds++
				}
			}
			return true
		})
		// The pushds left over are the last ones.
		for _, pos := range pushds[min(popds, len(pushds)):] {
			in.Add("pushd-without-popd", pos, 1, "pushd with no popd: the caller is left in another directory; popd before returning, or cd in a subshell")
		}
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		scan(fn)
	}
	scan(in.Tree)
}
