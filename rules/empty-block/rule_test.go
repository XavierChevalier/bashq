package emptyblock

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestEmptyBlock(t *testing.T) {
	checktest.Cases(t, "empty-block", "", []checktest.Case{
		{"empty then", "if a; then :; fi\n", "1:(top level)"},
		{"then with code", "if a; then b; fi\n", ""},
		{"empty else", "f() {\n  if a; then\n    b\n  else\n    true\n  fi\n}\n", "4:f"},
		{"empty elif", "if a; then b; elif c; then :; else d; fi\n", "1:(top level)"},
		{"empty loop body", "while a; do :; done\nfor x in y; do true; done\n", "1:(top level) 2:(top level)"},
		{"comment says it is deliberate", "if a; then\n  : # nothing to do yet\nfi\nwhile a; do\n  # wait\n  :\ndone\n", ""},
		{"empty last case branch", "case $x in\n  a) b ;;\n  *) ;;\nesac\n", "3:(top level)"},
		{"empty case branch before others excludes a value", "case $x in\n  a) ;;\n  *) b ;;\nesac\n", ""},
		{"last case branch with colon", "case $x in\n  a) b ;;\n  c) : ;;\nesac\n", "3:(top level)"},
	})
	fs, _ := checktest.Findings(t, "empty-block", "if a; then :; else b; fi\n", "")
	if f := fs[0]; f.Col != 7 || f.Message != "then does nothing: remove it, or invert the condition" {
		t.Errorf("finding = %+v", f)
	}
	// Only a then is fixed by inverting the condition.
	for src, want := range map[string]string{
		"if a; then b; else :; fi\n":             "else does nothing: remove it",
		"while a; do :; done\n":                  "loop body does nothing: remove the loop, or say in a comment that it waits on its condition",
		"case $x in\n  a) b ;;\n  *) ;;\nesac\n": "case branch does nothing: remove it",
	} {
		if fs, _ := checktest.Findings(t, "empty-block", src, ""); len(fs) != 1 || fs[0].Message != want {
			t.Errorf("%q: findings = %+v, want %q", src, fs, want)
		}
	}
}
