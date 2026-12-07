package casebranchlength

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestCaseBranchLength(t *testing.T) {
	long := "case $1 in\n  start)\n" + strings.Repeat("    step\n", 10) + "    ;;\n  stop) halt ;;\nesac\n"
	fs, got := checktest.Findings(t, "case-branch-length", long, "")
	if got != "2:(top level)" || fs[0].Value != 12 || fs[0].Message != "case branch start) is 12 lines long (max 10)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "case-branch-length", "", []checktest.Case{
		{"ten is the max", "case $1 in\n  a)\n" + strings.Repeat("    step\n", 8) + "    ;;\nesac\n", ""},
		{"last branch without ;;", "f() {\n  case $1 in\n    a) x ;;\n    *)\n" + strings.Repeat("      step\n", 10) + "  esac\n}\n", "4:f"},
	})
	fs, _ = checktest.Findings(t, "case-branch-length", "case $1 in\n  -h|--help)\n"+strings.Repeat("    step\n", 10)+"    ;;\nesac\n", "")
	if len(fs) != 1 || !strings.HasPrefix(fs[0].Message, "case branch -h|--help) is 12 lines long") {
		t.Errorf("alternatives: %+v", fs)
	}
}
