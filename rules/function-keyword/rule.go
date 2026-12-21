package functionkeyword

import (
	"bytes"
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "function-keyword",
		Summary:        "function declarations mix function f, f() and function f()",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(conventionsFunctionKeyword)
}

// conventionsFuncStyles are the ways to declare a function, the preferred
// one first (Google's shell style guide: parentheses required).
var conventionsFuncStyles = []string{"f()", "function f()", "function f"}

func conventionsFuncStyle(fn *syntax.FuncDecl) string {
	switch {
	case !fn.RsrvWord:
		return "f()"
	case fn.Parens:
		return "function f()"
	}
	return "function f"
}

// conventionsFunctionKeyword reports the function declarations whose style
// (f(), function f, function f()) is not the most common one in the
// project: bash accepts the three, a project should pick one.
func conventionsFunctionKeyword(p *check.Workspace) {
	if !p.On("function-keyword") {
		return
	}
	type decl struct {
		file *check.ProjectFile
		fn   *syntax.FuncDecl
	}
	var decls []decl
	count := map[string]int{}
	for _, f := range p.Files {
		for _, fn := range check.FuncDecls(f.Tree) {
			decls = append(decls, decl{f, fn})
			count[conventionsFuncStyle(fn)]++
		}
	}
	majority := conventionsFuncStyles[0]
	for _, style := range conventionsFuncStyles {
		if count[style] > count[majority] {
			majority = style
		}
	}
	for _, d := range decls {
		if style := conventionsFuncStyle(d.fn); style != majority {
			p.Add(d.file, "function-keyword", int(d.fn.Pos().Line()), int(d.fn.Pos().Col()), 1,
				fmt.Sprintf("%s is declared as %s, the project declares functions as %s (%d of %d): use one style", d.fn.Name.Value, style, majority, count[majority], len(decls)))
			if edit, ok := conventionsRestyle(d.file.Src, d.fn, majority); ok {
				p.Fix(edit)
			}
		}
	}
}

// conventionsRestyle declares a function in another style. Only one whose
// body is { … }: function f ( … ) reads as f() for a subshell.
func conventionsRestyle(src []byte, fn *syntax.FuncDecl, style string) (check.Edit, bool) {
	if _, ok := fn.Body.Cmd.(*syntax.Block); !ok || !check.Holds(src, fn.Name.Pos(), fn.Name.Value) || !check.Holds(src, fn.Body.Pos(), "{") {
		return check.Edit{}, false
	}
	start, end := int(fn.Pos().Offset()), int(fn.Name.End().Offset())
	if fn.Parens {
		closing := bytes.IndexByte(src[end:fn.Body.Pos().Offset()], ')')
		if closing < 0 {
			return check.Edit{}, false
		}
		end += closing + 1
	}
	text := fn.Name.Value
	if strings.HasPrefix(style, "function ") {
		text = "function " + text
	}
	if strings.HasSuffix(style, "()") {
		text += "()"
	}
	if end == int(fn.Body.Pos().Offset()) {
		text += " " // f(){
	}
	return check.Edit{Start: start, End: end, Text: text}, true
}
