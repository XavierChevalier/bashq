package thendosameline

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "then-do-same-line",
		Summary:        "then or do alone on its line",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(layoutThenDoSameLine)
}

// layoutThenDoSameLine reports a then or a do on a line of its own, below
// its condition, instead of `if …; then` and `for …; do` on one line, as in
// Google's shell style guide.
func layoutThenDoSameLine(in *check.Inspector) {
	if !in.On("then-do-same-line") {
		return
	}
	visit := func(keyword syntax.Pos, word string, after syntax.Node) {
		if !keyword.IsValid() || after == nil || !after.End().IsValid() {
			return
		}
		if keyword.Line() > after.End().Line() {
			in.Add("then-do-same-line", keyword, 1, word+" is alone on its line: put it after the condition, `; "+word+"`")
			if edit, ok := layoutJoin(in.Src, after, keyword); ok && check.Holds(in.Src, keyword, word) {
				in.Fix(edit)
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if len(c.Cond) > 0 {
				visit(c.ThenPos, "then", c.Cond[len(c.Cond)-1])
			}
		case *syntax.WhileClause:
			if len(c.Cond) > 0 {
				visit(c.DoPos, "do", c.Cond[len(c.Cond)-1])
			}
		case *syntax.ForClause:
			if !c.Braces {
				visit(c.DoPos, "do", c.Loop)
			}
		}
		return true
	})
}

// layoutJoin puts a keyword after its condition. Not over a comment, nor
// after a heredoc, whose body stands between them.
func layoutJoin(src []byte, after syntax.Node, keyword syntax.Pos) (check.Edit, bool) {
	from, to := int(after.End().Offset()), int(keyword.Offset())
	if from < 1 || strings.Trim(string(src[from:to]), "; \t\r\n") != "" || src[from-1] == '&' {
		return check.Edit{}, false
	}
	heredoc := false
	syntax.Walk(after, func(n syntax.Node) bool {
		if r, ok := n.(*syntax.Redirect); ok && r.Hdoc != nil {
			heredoc = true
		}
		return !heredoc
	})
	text := "; "
	if src[from-1] == ';' {
		text = " "
	}
	return check.Edit{Start: from, End: to, Text: text}, !heredoc
}
