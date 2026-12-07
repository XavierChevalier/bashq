package bashversion

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "bash-version",
		Summary:        "a feature newer than the bash version targeted",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
		Options:        map[string]string{"target": "3.2"},
	})
	check.RegisterFileCheck(reliabilityBashVersion)
}

// reliabilityBashVersion reports the bash features newer than the version
// a project targets (option target, default 3.2: the bash of macOS).
func reliabilityBashVersion(in *check.Inspector) {
	if !in.On("bash-version") {
		return
	}
	target, ok := reliabilityParseVersion(in.Option("bash-version", "target"))
	if !ok {
		return
	}
	why := "raise rules.bash-version.options.target if you no longer support bash " + in.Option("bash-version", "target")
	if target[0] < 4 {
		why = "macOS still ships bash 3.2; raise rules.bash-version.options.target if you do not support it"
	}
	report := func(pos syntax.Pos, feature, version string) {
		v, _ := reliabilityParseVersion(version)
		if reliabilityNewer(v, target) {
			in.Add("bash-version", pos, 1, fmt.Sprintf("%s needs bash %s, newer than the %s targeted: %s", feature, version, in.Option("bash-version", "target"), why))
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			if c.Variant.Value == "export" || c.Variant.Value == "readonly" {
				return true // export -n unexports, since bash 2
			}
			for _, flag := range check.ReliabilityDeclFlags(c) {
				if strings.Contains(flag, "A") {
					report(c.Pos(), c.Variant.Value+" -A (associative array)", "4.0")
				}
				if strings.Contains(flag, "g") {
					report(c.Pos(), c.Variant.Value+" -g", "4.2")
				}
				if strings.Contains(flag, "n") {
					report(c.Pos(), c.Variant.Value+" -n (name reference)", "4.3")
				}
			}
		case *syntax.ParamExp:
			if c.Exp != nil {
				switch c.Exp.Op {
				case syntax.UpperFirst, syntax.UpperAll, syntax.LowerFirst, syntax.LowerAll:
					report(c.Pos(), "${var"+c.Exp.Op.String()+"} (case conversion)", "4.0")
				case syntax.OtherParamOps:
					report(c.Pos(), "${var@…} (transformation)", "4.4")
				}
			}
			if c.Slice != nil && reliabilityNegative(c.Slice.Length) {
				report(c.Pos(), "a negative length in ${var:offset:-length}", "4.2")
			}
			if reliabilityNegative(c.Index) {
				report(c.Pos(), "a negative array index ${array[-1]}", "4.3")
			}
			if c.Param != nil {
				switch c.Param.Value {
				case "EPOCHSECONDS", "EPOCHREALTIME", "BASH_ARGV0":
					report(c.Pos(), "$"+c.Param.Value, "5.0")
				case "SRANDOM":
					report(c.Pos(), "$SRANDOM", "5.1")
				}
			}
		case *syntax.UnaryTest:
			if c.Op == syntax.TsVarSet {
				report(c.OpPos, "[[ -v var ]]", "4.2")
			}
		case *syntax.CallExpr:
			name, args := check.Command(c)
			switch name {
			case "mapfile", "readarray":
				report(c.Pos(), name, "4.0")
			case "wait":
				for _, w := range args {
					if v, _ := check.Static(w); strings.HasPrefix(v, "-") && strings.Contains(v, "n") {
						report(c.Pos(), "wait -n", "4.3")
					}
				}
			case "shopt":
				for _, w := range args {
					if v, _ := check.Static(w); v == "globstar" {
						report(c.Pos(), "shopt globstar (**)", "4.0")
					}
				}
			}
		case *syntax.BinaryCmd:
			if c.Op == syntax.PipeAll {
				report(c.OpPos, "|&", "4.0")
			}
		case *syntax.Redirect:
			if c.Op == syntax.AppAll {
				report(c.OpPos, "&>>", "4.0")
			}
		case *syntax.CaseItem:
			if c.Op == syntax.Fallthrough || c.Op == syntax.Resume {
				report(c.OpPos, c.Op.String()+" in a case", "4.0")
			}
		case *syntax.CoprocClause:
			report(c.Pos(), "coproc", "4.0")
		case *syntax.Lit:
			if reliabilityBraceStep.MatchString(c.Value) {
				report(c.Pos(), "a brace expansion with a step ({1..9..2})", "4.0")
			}
		}
		return true
	})
}

// reliabilityNegative reports whether an arithmetic expression is a
// negative constant: -1, - 1.
func reliabilityNegative(x syntax.ArithmExpr) bool {
	switch a := x.(type) {
	case *syntax.UnaryArithm:
		return a.Op == syntax.Minus && !a.Post
	case *syntax.Word:
		return strings.HasPrefix(a.Lit(), "-")
	}
	return false
}

// reliabilityBraceStep matches {from..to..step}.
var reliabilityBraceStep = regexp.MustCompile(`\{[^{}\s]*\.\.[^{}\s]*\.\.[^{}\s]*\}`)

// reliabilityParseVersion parses "major.minor" (or "major").
func reliabilityParseVersion(s string) ([2]int, bool) {
	major, minor, _ := strings.Cut(strings.TrimSpace(s), ".")
	m, err := strconv.Atoi(major)
	if err != nil {
		return [2]int{}, false
	}
	n := 0
	if minor != "" {
		if n, err = strconv.Atoi(minor); err != nil {
			return [2]int{}, false
		}
	}
	return [2]int{m, n}, true
}

// reliabilityNewer reports whether version a is newer than b.
func reliabilityNewer(a, b [2]int) bool {
	return a[0] > b[0] || (a[0] == b[0] && a[1] > b[1])
}
