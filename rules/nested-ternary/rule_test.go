package nestedternary

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestNestedTernary(t *testing.T) {
	fs, got := checktest.Findings(t, "nested-ternary", "f() {\n  (( x = a ? b ? 1 : 2 : 3 ))\n}\n", "")
	if got != "2:f" || fs[0].Message != "nested ?: operators: use an if" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "nested-ternary", "", []checktest.Case{
		{"one ternary", "(( x = a ? 1 : 2 ))\n", ""},
		{"in an arithmetic expansion", "echo $(( a ? 1 : b ? 2 : 3 ))\n", "1:(top level)"},
		{"in the condition", "(( x = (a ? b : c) ? 1 : 2 ))\n", "1:(top level)"},
		{"two ternaries side by side", "(( x = a ? 1 : 2, y = b ? 3 : 4 ))\n", ""},
	})
	if fs, _ := checktest.Findings(t, "nested-ternary", "(( x = a ? b ? 1 : c ? 2 : 3 : 4 ))\n", ""); len(fs) != 2 {
		t.Errorf("three levels: want each inner once, got %+v", fs)
	}
}
