package casetoomanybranches

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

// complexityCase returns a case on $1 with n branches, each one line.
func complexityCase(n int) string {
	var b strings.Builder
	b.WriteString("f() {\n  case $1 in\n")
	for i := range n {
		b.WriteString("    v" + string(rune('a'+i%26)) + string(rune('a'+i/26)) + ") x ;;\n")
	}
	b.WriteString("  esac\n}\n")
	return b.String()
}

func TestCaseTooManyBranches(t *testing.T) {
	fs, got := checktest.Findings(t, "case-too-many-branches", complexityCase(31), "")
	if got != "2:f" || fs[0].Value != 31 || fs[0].Col != 3 || fs[0].Message != "case has 31 branches (max 30)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "case-too-many-branches", "", []checktest.Case{
		{"thirty is the max", complexityCase(30), ""},
		{"alternatives are one branch", "case $1 in\n  a|b|c|d) x ;;\nesac\n", ""},
	})
	if _, got := checktest.Findings(t, "case-too-many-branches", "case $1 in\n  a) x ;;\n  b) y ;;\n  *) z ;;\nesac\n", "rules:\n  case-too-many-branches: {max: 2}\n"); got != "1:(top level)" {
		t.Errorf("max 2: %q", got)
	}
}
