package missingargcheck

import (
	"fmt"
	"strconv"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "missing-arg-check",
		Summary:        "a function reads $1 without checking it was given",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityMissingArgCheck)
}

// reliabilityMissingArgCheck reports, once per function, the first
// positional parameter it reads without checking that the caller gave it:
// an empty value then goes on silently (rm -rf "$1/" …).
func reliabilityMissingArgCheck(in *check.Inspector) {
	// With nounset, the shell already stops on a missing argument.
	if !in.On("missing-arg-check") || check.ReliabilityShellOptions(in)["nounset"] {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		var reads []*syntax.ParamExp
		checked := map[string]bool{}
		all := false // $# or shift: the function looks at its arguments
		tested := func(w *syntax.Word) {
			if w == nil {
				return
			}
			syntax.Walk(w, func(n syntax.Node) bool {
				if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil {
					checked[p.Param.Value] = true
				}
				return true
			})
		}
		check.WalkBody(fn, false, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.ParamExp:
				if c.Param == nil {
					return true
				}
				if c.Param.Value == "#" {
					all = true
				}
				if k, err := strconv.Atoi(c.Param.Value); err == nil && k > 0 {
					if c.Exp != nil && reliabilityGuardOps[c.Exp.Op] {
						checked[c.Param.Value] = true
					}
					reads = append(reads, c)
				}
			case *syntax.UnaryTest:
				if c.Op == syntax.TsEmpStr || c.Op == syntax.TsNempStr {
					if w, ok := c.X.(*syntax.Word); ok {
						tested(w)
					}
				}
			case *syntax.TestClause:
				// [[ $1 ]] is [[ -n $1 ]].
				if w, ok := c.X.(*syntax.Word); ok {
					tested(w)
				}
			case *syntax.CallExpr:
				name, _ := check.Static(check.ReliabilityFirst(c))
				if name == "shift" {
					all = true
				}
				if (name == "[" || name == "test") && len(c.Args) >= 3 {
					for i, w := range c.Args[1 : len(c.Args)-1] {
						if v, _ := check.Static(w); v == "-z" || v == "-n" {
							tested(c.Args[i+2])
						}
					}
					// [ "$1" = "" ], [ "x$1" = "x" ]
					for i := 2; i+1 < len(c.Args); i++ {
						op, _ := check.Static(c.Args[i])
						if op != "=" && op != "==" && op != "!=" {
							continue
						}
						if v, ok := check.Static(c.Args[i+1]); ok && (v == "" || v == "x" || v == "X") {
							tested(c.Args[i-1])
						}
						if v, ok := check.Static(c.Args[i-1]); ok && (v == "" || v == "x" || v == "X") {
							tested(c.Args[i+1])
						}
					}
				}
			case *syntax.BinaryTest:
				// [[ $1 == "" ]]
				switch c.Op {
				case syntax.TsMatch, syntax.TsMatchShort, syntax.TsNoMatch:
					x, _ := c.X.(*syntax.Word)
					y, _ := c.Y.(*syntax.Word)
					if v, ok := check.Static(y); ok && v == "" {
						tested(x)
					}
					if v, ok := check.Static(x); ok && v == "" {
						tested(y)
					}
				}
			}
			return true
		})
		if all {
			continue
		}
		for _, p := range reads {
			if checked[p.Param.Value] {
				continue
			}
			in.Add("missing-arg-check", p.Pos(), 1, fmt.Sprintf("%s reads $%s without checking that it was given: an empty value goes on silently; use ${%s:?…}, a default ${%s:-…}, or test $#",
				fn.Name.Value, p.Param.Value, p.Param.Value, p.Param.Value))
			break
		}
	}
}

// reliabilityGuardOps are the expansions that handle a missing value:
// ${1:?…} fails, ${1:-…} defaults, ${1:+…} only uses it when set.
var reliabilityGuardOps = map[syntax.ParExpOperator]bool{
	syntax.ErrorUnset: true, syntax.ErrorUnsetOrNull: true,
	syntax.DefaultUnset: true, syntax.DefaultUnsetOrNull: true,
	syntax.AlternateUnset: true, syntax.AlternateUnsetOrNull: true,
}
