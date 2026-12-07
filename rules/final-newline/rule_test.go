package finalnewline

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFinalNewline(t *testing.T) {
	checktest.Cases(t, "final-newline", "", []checktest.Case{
		{"missing", "echo hi", "1:"},
		{"present", "echo hi\n", ""},
		{"empty file", "", ""},
		{"missing after a function", "f() {\n  :\n}", "1:"},
	})
	fs, _ := checktest.Findings(t, "final-newline", "echo hi", "")
	if f := fs[0]; f.Function != "" || f.Severity != "note" || f.Message != "file does not end with a line feed: add one" {
		t.Errorf("finding = %+v", f)
	}
}
