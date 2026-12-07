package invertedcondition

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestInvertedCondition(t *testing.T) {
	checktest.Cases(t, "inverted-condition", "", []checktest.Case{
		{"negated not-equal", "if ! [[ $a != b ]]; then c; fi\n", "1:(top level)"},
		{"negation inside the test", "f() {\n  [[ ! $n -lt 3 ]] && a\n  [[ ! ( $x == y ) ]] && b\n}\n", "2:f 3:f"},
		{"arithmetic", "! (( a < b )) && c\n(( !(a == b) )) && d\n", "1:(top level) 2:(top level)"},
		{"message", "! [[ $n -le 3 ]]\n", "1:(top level)"},
		{"a negated file test has no opposite", "! [[ -f $f ]] && a\n[[ ! -d $d ]] && b\n", ""},
		{"string < has no >= in [[ ]]", "! [[ $a < $b ]]\n", ""},
		{"a negated logical expression", "! [[ $a == x && $b == y ]]\n", ""},
		{"a negated command", "! grep -q x f\n", ""},
	})
	fs, _ := checktest.Findings(t, "inverted-condition", "! [[ $n -le 3 ]]\n", "")
	if fs[0].Message != "negated comparison: use -gt instead of the !" {
		t.Errorf("message = %q", fs[0].Message)
	}
}
