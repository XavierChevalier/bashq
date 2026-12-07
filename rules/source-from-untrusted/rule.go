package sourcefromuntrusted

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "source-from-untrusted",
		Summary:        "a file in /tmp or the current directory is sourced",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(sourceFromUntrustedCheck)
}

// sourceFromUntrustedPath returns the path a source command reads, as the
// script writes it without its double quotes: lib/$name.sh, not just its
// literal start lib/.
func sourceFromUntrustedPath(w *syntax.Word, literal string) string {
	if len(w.Parts) == 1 {
		if dq, ok := w.Parts[0].(*syntax.DblQuoted); ok {
			text := check.SecurityhostWordText(&syntax.Word{Parts: dq.Parts})
			if !strings.ContainsAny(text, "\"' \t\n") {
				return text
			}
		}
	}
	if text := check.SecurityhostWordText(w); !strings.ContainsAny(text, "\"' \t\n") {
		return text
	}
	return check.FirstField(literal)
}

// sourceFromUntrustedCheck reports source and . of a file any user can write
// (/tmp/env.sh) or of a relative path, which resolves from the current
// directory (and, for a bare name, the PATH), not from the script's.
func sourceFromUntrustedCheck(in *check.Inspector) {
	if !in.On("source-from-untrusted") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 2 {
			return true
		}
		if name, _ := check.Static(c.Args[0]); name != "source" && name != "." {
			return true
		}
		w := c.Args[1]
		p := check.Prefix(w)
		path := sourceFromUntrustedPath(w, p)
		for _, dir := range check.PublicDirs {
			if strings.HasPrefix(p, dir) {
				in.Add("source-from-untrusted", c.Pos(), 1, fmt.Sprintf("%s sources %s, which any user can write: source files the script owns", c.Args[0].Lit(), path))
				return true
			}
		}
		// A path that starts with an expansion ($dir/lib.sh, "$(dirname
		// "$0")/lib.sh") is anchored by the script, or not judged; ~ is
		// the home directory.
		if p == "" || strings.HasPrefix(p, "/") || sourceFromUntrustedTilde(w) {
			return true
		}
		rel := strings.TrimPrefix(path, "./")
		in.Add("source-from-untrusted", c.Pos(), 1, fmt.Sprintf("%s sources %s from the current directory, not from the script's: anchor it, %s \"$(dirname \"${BASH_SOURCE[0]}\")/%s\"", c.Args[0].Lit(), path, c.Args[0].Lit(), rel))
		return true
	})
}

// sourceFromUntrustedTilde reports whether a word starts with an unquoted ~,
// which the shell expands to a home directory.
func sourceFromUntrustedTilde(w *syntax.Word) bool {
	if len(w.Parts) == 0 {
		return false
	}
	lit, ok := w.Parts[0].(*syntax.Lit)
	return ok && strings.HasPrefix(lit.Value, "~")
}
