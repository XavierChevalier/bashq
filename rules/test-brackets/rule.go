package testbrackets

import (
	"path"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "test-brackets",
		Summary:        "[ … ] or test in a bash script instead of [[ … ]]",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(layoutTestBrackets)
}

// layoutTestBrackets reports [ … ] and test in a script whose shell has
// [[ … ]], which neither splits words nor expands globs, and knows &&, ||,
// == patterns and =~.
func layoutTestBrackets(in *check.Inspector) {
	if !in.On("test-brackets") || !layoutHasDoubleBrackets(in) {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		switch name, _ := check.Static(c.Args[0]); name {
		case "[", "test":
			in.Add("test-brackets", c.Args[0].Pos(), 1, name+" in a bash script: use [[ … ]], which does not split words nor expand globs")
		}
		return true
	})
}

// layoutHasDoubleBrackets reports whether a script runs in a shell that has
// [[ … ]]: its shebang names bash, ksh or zsh, or, without a shebang, its
// name ends in .bash. A .sh file without a shebang may be a POSIX library.
func layoutHasDoubleBrackets(in *check.Inspector) bool {
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		for _, f := range strings.Fields(strings.TrimPrefix(in.Lines[0], "#!")) {
			switch path.Base(strings.TrimSuffix(f, "\r")) {
			case "bash", "ksh", "zsh", "mksh":
				return true
			}
		}
		return false
	}
	return strings.HasSuffix(in.File.Path, ".bash")
}
