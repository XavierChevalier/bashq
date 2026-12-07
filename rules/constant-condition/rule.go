package constantcondition

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "constant-condition",
		Summary:        "a condition is always true or always false",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicConstantCondition)
}

// logicConstantCondition reports a test whose operands are all literals,
// so its answer never changes: [[ yes ]], [[ -n x ]], [[ 1 -eq 1 ]],
// [ a = b ], (( 2 > 1 )), and if or while on the commands true or false.
// The words true and false alone in a test are boolean-literal's; while
// true and until false are unbounded-loop's; a literal next to an
// expansion ([[ -n "$x " ]]) is ShellCheck's SC2157.
func logicConstantCondition(in *check.Inspector) {
	if !in.On("constant-condition") {
		return
	}
	report := func(pos syntax.Pos) {
		in.Add("constant-condition", pos, 1, "this condition is made of literals: its answer never changes")
	}
	isBoolWord := func(w *syntax.Word) bool {
		v, ok := check.Static(w)
		return ok && (v == "true" || v == "false")
	}
	handled := map[syntax.Node]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.TestClause:
			if w, ok := c.X.(*syntax.Word); ok && isBoolWord(w) {
				return true
			}
			if check.LogicLiteralTest(c.X) {
				report(c.Left)
			}
		case *syntax.CallExpr:
			if len(c.Args) < 2 {
				return true
			}
			name, _ := check.Static(c.Args[0])
			args := c.Args[1:]
			if name == "[" {
				args = args[:len(args)-1]
			} else if name != "test" {
				return true
			}
			if len(args) == 0 || (len(args) == 1 && isBoolWord(args[0])) {
				return true
			}
			for _, w := range args {
				v, ok := check.Static(w)
				if !ok || (len(v) == 2 && v[0] == '-' && !logicStringTestOperators[v]) {
					return true // an expansion, or a file test (-f, -d…)
				}
			}
			report(c.Pos())
		case *syntax.IfClause:
			if _, constant := logicConstantStatus(c.Cond); constant {
				handled[c.Cond[0].Cmd] = true
				report(c.Cond[0].Pos())
			}
		case *syntax.WhileClause:
			succeeds, constant := logicConstantStatus(c.Cond)
			if !constant {
				return true
			}
			handled[c.Cond[0].Cmd] = true
			// A loop that never ends is unbounded-loop's; one that never
			// runs is this rule's.
			if succeeds == c.Until {
				report(c.Cond[0].Pos())
			}
		case *syntax.ArithmCmd:
			if !handled[c] && check.LogicLiteralArithm(c.X) {
				report(c.Left)
			}
		}
		return true
	})
}

// logicConstantStatus tells whether a condition is one constant command
// (true, false, or an arithmetic test of literals) and whether it succeeds.
func logicConstantStatus(cond []*syntax.Stmt) (succeeds, constant bool) {
	if len(cond) != 1 || cond[0].Background || len(cond[0].Redirs) > 0 {
		return false, false
	}
	switch c := cond[0].Cmd.(type) {
	case *syntax.CallExpr:
		if len(c.Args) != 1 || len(c.Assigns) > 0 {
			return false, false
		}
		switch v, _ := check.Static(c.Args[0]); v {
		case "true", ":":
			succeeds = true
		case "false":
		default:
			return false, false
		}
	case *syntax.ArithmCmd:
		w, ok := c.X.(*syntax.Word)
		if !ok || !check.LogicLiteralArithm(c.X) {
			return false, false
		}
		succeeds = strings.Trim(w.Lit(), "0") != ""
	default:
		return false, false
	}
	return succeeds != cond[0].Negated, true
}

// logicStringTestOperators are the operators of [ and test that read no
// file.
var logicStringTestOperators = map[string]bool{
	"-n": true, "-z": true, "-eq": true, "-ne": true, "-lt": true, "-le": true,
	"-gt": true, "-ge": true, "-a": true, "-o": true,
}
