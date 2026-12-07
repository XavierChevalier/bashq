package constantnaming

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/metrics"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "constant-naming",
		Summary:        "a readonly or exported name does not follow the naming convention",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultPattern: `^[A-Z_][A-Z0-9_]*$`,
	})
	check.RegisterFileCheck(conventionsConstantNaming)
}

// conventionsConstantNaming reports the constants and environment
// variables whose name does not match the pattern: names declared with
// readonly or export, or with declare -r / -x outside functions (or with
// -g inside one). local -r is a local constant: variable-naming.
func conventionsConstantNaming(in *check.Inspector) {
	if !in.On("constant-naming") {
		return
	}
	re := in.Pattern("constant-naming")
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		d, ok := n.(*syntax.DeclClause)
		if !ok {
			return true
		}
		flags := check.ConventionsDeclFlags(d)
		if strings.ContainsAny(flags, "fn") {
			return true // export -f, declare -n: functions and references
		}
		switch d.Variant.Value {
		case "readonly", "export":
		case "declare", "typeset":
			if !strings.ContainsAny(flags, "rx") {
				return true
			}
			inFunction := in.File.FunctionAt(int(d.Pos().Line())).Name != metrics.TopLevel
			if inFunction && !strings.ContainsRune(flags, 'g') {
				return true
			}
		default:
			return true
		}
		for _, a := range d.Args {
			if a.Name == nil || re.MatchString(a.Name.Value) {
				continue
			}
			in.Add("constant-naming", a.Name.Pos(), 1, fmt.Sprintf("constant name %s does not match %s", a.Name.Value, re))
		}
		return true
	})
}
