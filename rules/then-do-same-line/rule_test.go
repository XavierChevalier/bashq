package thendosameline

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestThenDoSameLine(t *testing.T) {
	checktest.Cases(t, "then-do-same-line", "", []checktest.Case{
		{"then alone", "if a\nthen\n  b\nfi\n", "2:(top level)"},
		{"same line", "if a; then\n  b\nfi\n", ""},
		{"do alone after for", "f() {\n  for x in a b\n  do\n    :\n  done\n}\n", "3:f"},
		{"do alone after while", "while a\ndo\n  :\ndone\n", "2:(top level)"},
		{"for without in", "for x\ndo :; done\n", "2:(top level)"},
		{"c-style for", "for ((i = 0; i < 3; i++))\ndo :; done\n", "2:(top level)"},
		{"same line do", "for x in a; do :; done\nuntil b; do :; done\n", ""},
		{"elif then alone", "if a; then :\nelif b\nthen :\nfi\n", "3:(top level)"},
		{"condition over lines, then on its last", "if a &&\n  b; then\n  :\nfi\n", ""},
		{"one-liner", "if a; then b; fi\n", ""},
	})
	fs, _ := checktest.Findings(t, "then-do-same-line", "if a\nthen :; fi\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "then is alone on its line: put it after the condition, `; then`" {
		t.Errorf("finding = %+v", f)
	}
}
