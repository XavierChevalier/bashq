package tmpwithoutcleanup

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "tmp-without-cleanup",
		Summary:        "a temporary file with no trap to remove it",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityTmpWithoutCleanup)
}

// reliabilityTmpWithoutCleanup reports the variables assigned a file or a
// directory made by mktemp in a file that sets no trap to remove it: an
// error, set -e or Ctrl-C leaves it behind.
func reliabilityTmpWithoutCleanup(in *check.Inspector) {
	if !in.On("tmp-without-cleanup") {
		return
	}
	type made struct {
		name string
		pos  syntax.Pos
	}
	var temps []made
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if a, ok := n.(*syntax.Assign); ok && a.Name != nil && a.Value != nil && reliabilityRunsMktemp(a.Value) {
			temps = append(temps, made{a.Name.Value, a.Pos()})
		}
		return true
	})
	if len(temps) == 0 {
		return
	}
	actions := reliabilityExitTraps(in)
	reported := map[string]bool{}
	for _, t := range temps {
		if reported[t.name] || reliabilityCleans(actions, t.name) {
			continue
		}
		reported[t.name] = true
		in.Add("tmp-without-cleanup", t.pos, 1, t.name+" holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf \"$"+t.name+"\"' EXIT")
	}
}

// reliabilityExitSignals are the traps that run when a script ends,
// whatever the reason: INT or TERM alone miss the normal exit, and RETURN
// misses an exit, set -e or Ctrl-C in the function, which end the script
// without running it.
var reliabilityExitSignals = map[string]bool{"EXIT": true, "0": true, "SIGEXIT": true}

// reliabilityExitTraps returns the code of the traps on exit of a file:
// the text of their action, followed by the source of the functions of
// the file it calls (trap cleanup EXIT).
func reliabilityExitTraps(in *check.Inspector) []string {
	bodies := map[string]string{}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil {
			bodies[fn.Name.Value] = string(in.Src[fn.Pos().Offset():fn.End().Offset()])
		}
	}
	var out []string
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 3 {
			return true
		}
		if name, _ := check.Static(c.Args[0]); name != "trap" {
			return true
		}
		exit := false
		for _, w := range c.Args[2:] {
			if v, _ := check.Static(w); reliabilityExitSignals[strings.ToUpper(v)] {
				exit = true
			}
		}
		if !exit {
			return true
		}
		action := string(in.Src[c.Args[1].Pos().Offset():c.Args[1].End().Offset()])
		if _, ok := check.Static(c.Args[1]); !ok && strings.TrimLeft(check.Prefix(c.Args[1]), "\"'") == "" {
			// trap "$cleanup" EXIT: bashq cannot read the action; give it
			// the benefit of the doubt.
			action += "\nrm"
		}
		for _, word := range strings.FieldsFunc(action, func(r rune) bool {
			return !(r == '_' || r == ':' || r == '-' || r == '.' || unicode.IsLetter(r) || unicode.IsDigit(r))
		}) {
			action += "\n" + bodies[word]
		}
		out = append(out, action)
		return true
	})
	return out
}

var reliabilityRm = regexp.MustCompile(`(^|[^\w-])rm\b`)

// reliabilityCleans reports whether one of the trap actions removes the
// file in a variable: it mentions the variable, or runs rm.
func reliabilityCleans(actions []string, name string) bool {
	mention := regexp.MustCompile(`\$\{?` + regexp.QuoteMeta(name) + `\b`)
	for _, a := range actions {
		if mention.MatchString(a) || reliabilityRm.MatchString(a) {
			return true
		}
	}
	return false
}

// reliabilityRunsMktemp reports whether a word holds a $( … ) that runs
// mktemp.
func reliabilityRunsMktemp(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok {
			if name, _ := check.Command(c); name == "mktemp" {
				found = true
			}
		}
		return !found
	})
	return found
}
