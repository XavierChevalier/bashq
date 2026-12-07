package hardcodeduri

import (
	"fmt"
	"regexp"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "hardcoded-uri",
		Summary:        "the same URL written twice in a file: make it a constant",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(hardcodedURICheck)
}

var hardcodedURIPattern = regexp.MustCompile(`[a-zA-Z][a-zA-Z0-9+.-]*://[^\s"'<>]+`)

// hardcodedURICheck reports a URL written again in a file: when it
// changes, every copy has to be found. The literal start of a word counts
// (https://x.io/dl/ in "https://x.io/dl/$version"), so a base URL
// followed by different expansions is reported too. Heredoc bodies, which are text,
// and comments are not read.
func hardcodedURICheck(in *check.Inspector) {
	if !in.On("hardcoded-uri") {
		return
	}
	first := map[string]int{}
	scan := func(w *syntax.Word) {
		for _, url := range hardcodedURIPattern.FindAllString(check.Prefix(w), -1) {
			line := int(w.Pos().Line())
			if at, ok := first[url]; ok && at != line {
				in.Add("hardcoded-uri", w.Pos(), 1, fmt.Sprintf("%s is written again (first on line %d): make it a constant", url, at))
				continue
			}
			if _, ok := first[url]; !ok {
				first[url] = line
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			if c.Hdoc == nil && c.Word != nil {
				scan(c.Word)
			}
			return false
		case *syntax.Word:
			scan(c)
		}
		return true
	})
}
