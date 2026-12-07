package mainfunction

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "main-function",
		Summary:        "a long script runs its code without a main function",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     50,
	})
	check.RegisterFileCheck(conventionsMainFunction)
}

// conventionsMainFunction reports a long script that does its work at the
// top level instead of in a main function called on its last line. The
// value is the length of the file: a short script is fine as it is.
func conventionsMainFunction(in *check.Inspector) {
	if !in.On("main-function") || !strings.HasPrefix(in.Lines[0], "#!") {
		return
	}
	defined := map[string]bool{}
	for _, fn := range in.File.Functions {
		defined[fn.Name] = true
	}
	stmts := in.Tree.Stmts
	if n := len(stmts); n > 0 && conventionsCallsDefined(stmts[n-1], defined) {
		stmts = stmts[:n-1]
	}
	for _, s := range stmts {
		if check.ConventionsRuns(s) {
			in.AddFile("main-function", in.File.Lines, fmt.Sprintf("script is %d lines long and runs its code at the top level: move it into a main function, called last with main \"$@\"", in.File.Lines))
			return
		}
	}
}

// conventionsCallsDefined reports whether a statement calls a function of
// the file: main "$@", or [[ ${BASH_SOURCE[0]} == "$0" ]] && main "$@".
func conventionsCallsDefined(s *syntax.Stmt, defined map[string]bool) bool {
	found := false
	syntax.Walk(s, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			if name, _ := check.Static(c.Args[0]); defined[name] {
				found = true
			}
		}
		return !found
	})
	return found
}
