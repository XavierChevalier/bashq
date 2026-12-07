package duplicatedstring

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "duplicated-string",
		Summary:        "the same string written several times: make it a constant",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
		DefaultMax:     2,
	})
	check.RegisterFileCheck(conventionsDuplicatedString)
}

// conventionsMinString is the shortest string duplicated-string counts:
// short words (a flag, a branch name) are repeated for good.
const conventionsMinString = 10

// conventionsDuplicatedString reports a string written again and again in
// a file: a path, a host, a message. Each occurrence is a candidate whose
// value is its rank, so that Findings keeps those after the max: the third
// one by default. Only static words of at least 10 characters count, as
// arguments or assigned values; options (--no-pager), URLs (hardcoded-uri)
// and heredoc bodies do not.
func conventionsDuplicatedString(in *check.Inspector) {
	if !in.On("duplicated-string") {
		return
	}
	first := map[string]int{}
	seen := map[string]int{}
	count := func(w *syntax.Word) {
		v, ok := check.Static(w)
		if !ok || len(v) < conventionsMinString || strings.HasPrefix(v, "-") || strings.Contains(v, "://") {
			return
		}
		seen[v]++
		if seen[v] == 1 {
			first[v] = int(w.Pos().Line())
			return
		}
		in.Add("duplicated-string", w.Pos(), seen[v], fmt.Sprintf("%q is written %d times (first on line %d): make it a constant", v, seen[v], first[v]))
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			count(c.Word)
			return false // not the heredoc body
		case *syntax.CallExpr:
			for i, w := range c.Args {
				if i > 0 { // the command is a name, not a string
					count(w)
				}
			}
			for _, a := range c.Assigns {
				count(a.Value)
			}
		case *syntax.DeclClause:
			for _, a := range c.Args {
				if a.Name != nil {
					count(a.Value)
				}
			}
		}
		return true
	})
}
