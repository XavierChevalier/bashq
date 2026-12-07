package hardcodedsecret

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "hardcoded-secret",
		Summary:        "a password, token or key written in the code",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(hardcodedSecrets)
}

// hardcodedSecrets reports secrets written in the code: assigned to a
// variable named like one (PASSWORD=hunter2), given to an option
// (--token=abc), or with the format of a known credential anywhere, heredoc
// bodies included. A value with an expansion (TOKEN="$(vault read …)",
// PASSWORD=${PASSWORD:-}) comes from elsewhere and is not reported. One
// finding per line.
func hardcodedSecrets(in *check.Inspector) {
	if !in.On("hardcoded-secret") {
		return
	}
	lines := map[int]bool{}
	report := func(pos syntax.Pos, msg string) {
		if !lines[int(pos.Line())] {
			lines[int(pos.Line())] = true
			in.Add("hardcoded-secret", pos, 1, msg)
		}
	}
	scan := func(pos syntax.Pos, text string) {
		for _, sv := range check.SecretValues {
			if sv.Re.MatchString(text) {
				report(pos, fmt.Sprintf("%s is written in the code: read it from the environment or a secret store", sv.Name))
				return
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Assign:
			if c.Name == nil || !check.SecretName.MatchString(c.Name.Value) {
				return true
			}
			if v, ok := check.Static(c.Value); ok && v != "" {
				report(c.Pos(), fmt.Sprintf("%s holds a secret written in the code: read it from the environment or a secret store", c.Name.Value))
			}
		case *syntax.CallExpr:
			for _, w := range c.Args {
				v, ok := check.Static(w)
				if m := check.SecretOption.FindStringSubmatch(v); ok && m != nil {
					report(w.Pos(), fmt.Sprintf("--%s is given a secret written in the code: read it from the environment or a secret store", strings.ToLower(m[1])))
				}
			}
		case *syntax.Lit:
			scan(c.Pos(), c.Value)
		case *syntax.SglQuoted:
			scan(c.Pos(), c.Value)
		}
		return true
	})
	for _, c := range check.AllComments(in.Tree) {
		scan(c.Hash, c.Text)
	}
}
