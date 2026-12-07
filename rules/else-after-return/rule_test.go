package elseafterreturn

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestElseAfterReturn(t *testing.T) {
	checktest.Cases(t, "else-after-return", "", []checktest.Case{
		{"return then else", "f() {\n  if a; then\n    return 1\n  else\n    b\n  fi\n}\n", "4:f"},
		{"no jump", "if a; then b; else c; fi\n", ""},
		{"no else", "if a; then exit 1; fi\nb\n", ""},
		{"exit, break, continue, in a group", "for x in y; do\n  if a; then { echo e; continue; }; else b; fi\ndone\n", "2:(top level)"},
		{"every branch leaves", "if a; then exit 1; elif b; then exit 2; else c; fi\n", "1:(top level)"},
		{"an elif that does not leave", "if a; then exit 1; elif b; then c; else d; fi\n", ""},
		{"elif after a jump is not reported", "if a; then exit 1; elif b; then c; fi\n", ""},
	})
	fs, _ := checktest.Findings(t, "else-after-return", "if a; then exit 1; else b; fi\n", "")
	if f := fs[0]; f.Col != 20 || f.Message != "else after a branch that leaves: move its body after the fi" || f.Severity != "note" {
		t.Errorf("finding = %+v", f)
	}
}
