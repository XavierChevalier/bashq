package stringasarray

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "string-as-array",
		Summary:        "a list of words in a string, split unquoted: use an array",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsStringAsArray)
}

// conventionsStringAsArray reports a list of options kept in a string
// (opts="-a -v") and split by an unquoted expansion ($opts) as arguments of
// a command. The split also globs, and an option that holds a space or a
// quote cannot be written: an array keeps each word whole.
func conventionsStringAsArray(in *check.Inspector) {
	if !in.On("string-as-array") {
		return
	}
	lists := map[string]bool{}
	assign := func(a *syntax.Assign) {
		if a.Name == nil || a.Array != nil || a.Index != nil {
			return
		}
		v, ok := check.Static(a.Value)
		if ok && conventionsOptionList(v) {
			lists[a.Name.Value] = true
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			for _, a := range c.Args {
				assign(a)
			}
		case *syntax.CallExpr:
			for _, a := range c.Assigns {
				assign(a)
			}
		}
		return true
	})
	if len(lists) == 0 {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		for i, w := range c.Args {
			if len(w.Parts) != 1 {
				continue
			}
			p, ok := w.Parts[0].(*syntax.ParamExp)
			if !ok || p.Param == nil || p.Index != nil || p.Length || p.Excl || p.Exp != nil || p.Repl != nil || p.Slice != nil {
				continue
			}
			if !lists[p.Param.Value] {
				continue
			}
			name := p.Param.Value
			msg := fmt.Sprintf("$%s splits a string of options into words: make it an array, %s=(…), and pass \"${%s[@]}\"", name, name, name)
			if i == 0 {
				msg = fmt.Sprintf("$%s splits a string into a command and its options: make it an array, %s=(…), and run \"${%s[@]}\"", name, name, name)
			}
			in.Add("string-as-array", w.Pos(), 1, msg)
		}
		return true
	})
}

// conventionsOptionList reports whether a string is a list of words with
// an option among them: "-a -v", "ls -l".
func conventionsOptionList(v string) bool {
	words := strings.Fields(v)
	if len(words) < 2 {
		return false
	}
	for _, w := range words {
		if len(w) > 1 && w[0] == '-' {
			return true
		}
	}
	return false
}
