package conditioncomplexity

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestConditionComplexity(t *testing.T) {
	checktest.Cases(t, "condition-complexity", "", []checktest.Case{
		{"three is the max", "if [[ a && b || c && d ]]; then :; fi\n", ""},
		{"four in a test", "if [[ a && b || c && d || e ]]; then :; fi\n", "1:(top level)"},
		{"commands and tests add up", "f() {\n  if [[ a && b ]] && [[ c || d ]] && e; then :; fi\n}\n", "2:f"},
		{"each test counted once", "if [[ a && b ]]; then :; fi\n[[ a && b && c ]]\n", ""},
		{"standalone test", "[[ a && b || c && d || e ]] && echo\n", "1:(top level)"},
		{"arithmetic", "(( a && b || c && d || e ))\n", "1:(top level)"},
		{"while condition", "while [[ a && b ]] && (( c || d )) && e; do :; done\n", "1:(top level)"},
		{"elif counted on its own", "if a && b; then :; elif a && b && c && d && e; then :; fi\n", "1:(top level)"},
		{"[ -a -o ]", "if [ a -a b -o c -a d -o e ]; then :; fi\n", "1:(top level)"},
		{"parentheses", "[[ ( a && b ) || ( c && ( d || e ) ) ]]\n", "1:(top level)"},
		{"chained commands are no condition", "a && b && c && d && e && f\n", ""},
	})
	fs, _ := checktest.Findings(t, "condition-complexity", "f() {\n  if [[ a && b || c && d || e ]]; then :; fi\n}\n", "")
	if f := fs[0]; f.Value != 4 || f.Max != 3 || f.Col != 3 || f.Message != "condition has 4 logical operators (max 3)" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.Findings(t, "condition-complexity", "[[ a && b ]]\n", "rules:\n  condition-complexity: {max: 0}\n"); got != "" {
		t.Errorf("max 0 keeps the default: %q", got)
	}
	if _, got := checktest.Findings(t, "condition-complexity", "[[ a && b ]]\n", "rules:\n  condition-complexity: {max: 1}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
	if _, got := checktest.Findings(t, "condition-complexity", "[[ a && b || c ]]\n", "rules:\n  condition-complexity: {max: 1}\n"); got != "1:(top level)" {
		t.Errorf("over a configured max: %q", got)
	}
}
