package embeddedprogramlength

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "embedded-program-length",
		Summary:        "an awk, sed, jq or python program inside the script is too long",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     20,
	})
	check.RegisterFileCheck(complexityEmbeddedPrograms)
}

// complexityEmbeddedPrograms measures the programs in another language
// that a script holds (embedded-program-length), in lines: the program of
// awk, sed and jq, of perl -e, python -c, ruby -e, node -e, php -r, and the
// heredoc an interpreter reads on its standard input.
func complexityEmbeddedPrograms(in *check.Inspector) {
	if !in.On("embedded-program-length") {
		return
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		switch c := node.(type) {
		case *syntax.CallExpr:
			if lang, w := complexityProgram(c); w != nil {
				n := int(w.End().Line()) - int(w.Pos().Line()) + 1
				in.Add("embedded-program-length", c.Pos(), n, fmt.Sprintf("%s program is %d lines long: move it to a file of its own", lang, n))
			}
		case *syntax.Stmt:
			call, ok := c.Cmd.(*syntax.CallExpr)
			if !ok {
				return true
			}
			lang := check.ComplexityStdinInterpreter(call)
			if lang == "" {
				return true
			}
			for _, r := range c.Redirs {
				if r.Hdoc != nil {
					n := check.ComplexityHeredocLines(in, r)
					in.Add("embedded-program-length", call.Pos(), n, fmt.Sprintf("%s program is %d lines long: move it to a file of its own", lang, n))
				}
			}
		}
		return true
	})
}

// complexityValueOptions are, per language, the options followed by a
// value, which is not the program.
var complexityValueOptions = map[string]map[string]int{
	"awk": {"-F": 1, "-v": 1},
	"sed": {"-l": 1},
	"jq":  {"--arg": 2, "--argjson": 2, "--slurpfile": 2, "--rawfile": 2, "--indent": 1, "-L": 1},
}

// complexityProgram returns the language and the program word of a call to
// awk, sed, jq, perl -e, python -c…, or nil when the program comes from a
// file (-f) or the call is to something else.
func complexityProgram(c *syntax.CallExpr) (string, *syntax.Word) {
	name, args := check.Command(c)
	lang, ok := check.ComplexityLanguages[name]
	if !ok {
		return "", nil
	}
	values := complexityValueOptions[lang[0]]
	for i := 0; i < len(args); i++ {
		v, isStatic := check.Static(args[i])
		switch {
		case !isStatic:
			if lang[1] == "" {
				return lang[0], args[i]
			}
		case v == "-f" || v == "--from-file" || strings.HasPrefix(v, "--file"):
			return "", nil
		case lang[1] != "" && (v == lang[1] || (lang[0] == "perl" && v == "-E")):
			if i+1 < len(args) {
				return lang[0], args[i+1]
			}
			return "", nil
		case lang[0] == "sed" && (v == "-e" || v == "--expression"):
			if i+1 < len(args) {
				return lang[0], args[i+1]
			}
		case strings.HasPrefix(v, "-") && v != "-":
			i += values[v]
		case lang[1] == "":
			return lang[0], args[i]
		default:
			return "", nil // python script.py: a file
		}
	}
	return "", nil
}
