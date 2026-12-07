package functioncommentsections

import (
	"fmt"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "function-comment-sections",
		Summary:        "a function comment does not describe the arguments the function reads",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsFunctionCommentSections)
}

// conventionsArgumentWords are what a comment says of the arguments of a
// function: an Arguments section (Google's template), a $1, or a <name>
// placeholder.
var conventionsArgumentWords = regexp.MustCompile(`(?i)\b(arguments?|args?|params?|parameters?|usage)\b|\$\{?[1-9@*#]|<[\w.-]+>`)

// conventionsFunctionCommentSections reports the functions that have a
// header comment and take arguments, but whose comment does not describe
// them.
func conventionsFunctionCommentSections(in *check.Inspector) {
	if !in.On("function-comment-sections") {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		comment := conventionsHeader(in.Lines, int(fn.Pos().Line()))
		if comment == "" || !conventionsTakesArguments(fn) || conventionsArgumentWords.MatchString(comment) {
			continue
		}
		f := in.File.Function(fn.Name.Value)
		if f == nil {
			continue
		}
		in.AddFunc("function-comment-sections", f, 1, fmt.Sprintf("the comment of %s does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>)", fn.Name.Value))
	}
}

// conventionsHeader returns the text of the comment lines right above line,
// directives excepted, or "".
func conventionsHeader(lines []string, line int) string {
	var parts []string
	for l := line - 1; l > 0 && l <= len(lines); l-- {
		t := strings.TrimSpace(lines[l-1])
		if !strings.HasPrefix(t, "#") || strings.HasPrefix(t, "#!") {
			break
		}
		if text := strings.TrimPrefix(t, "#"); !check.IsDirective(text) {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}

// conventionsTakesArguments reports whether a function reads its
// arguments: $1…, $@, $*, $#, or shift.
func conventionsTakesArguments(fn *syntax.FuncDecl) bool {
	takes := false
	check.WalkBody(fn, false, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ParamExp:
			if c.Param != nil {
				switch v := c.Param.Value; {
				case v == "@" || v == "*" || v == "#":
					takes = true
				case len(v) > 0 && v[0] >= '1' && v[0] <= '9':
					takes = true
				}
			}
		case *syntax.CallExpr:
			if name, _ := check.Static(check.ConventionsFirstWord(c)); name == "shift" {
				takes = true
			}
		}
		return !takes
	})
	return takes
}
