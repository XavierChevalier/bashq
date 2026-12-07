package onestatementperline

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestOneStatementPerLine(t *testing.T) {
	checktest.Cases(t, "one-statement-per-line", "", []checktest.Case{
		{"two commands", "cd build; make\n", "1:(top level)"},
		{"background then a command", "sleep 1 & wait\n", "1:(top level)"},
		{"and list is one statement", "cd build && make\n", ""},
		{"if then on one line", "if a; then\n  b\nfi\n", ""},
		{"if one-liner with one command", "if a; then b; fi\n", ""},
		{"then body with two", "if a; then b; c; fi\n", "1:(top level)"},
		{"loop body with two", "f() {\n  for x in a; do b; c; done\n}\n", "2:f"},
		{"while body over lines", "while a; do\n  b; c\ndone\n", "2:(top level)"},
		{"one-line function", "die() { echo \"$*\" >&2; exit 1; }\n", ""},
		{"one-line guard block", "f() {\n  cd x || { echo no >&2; return 1; }\n}\n", ""},
		{"one-line subshell", "(cd x; make)\n", ""},
		{"block over lines", "{\n  a; b\n}\n", "2:(top level)"},
		{"case branch", "case $1 in\n  -h) usage; exit 0 ;;\nesac\n", ""},
		{"command substitution", "x=$(cd y; pwd)\n", ""},
		{"three on one line, one finding", "a; b; c\n", "1:(top level)"},
		{"separate lines", "a\nb\n", ""},
	})
	fs, _ := checktest.Findings(t, "one-statement-per-line", "cd build; make\n", "")
	if f := fs[0]; f.Col != 11 || f.Message != "several commands on one line: put each on its own line" {
		t.Errorf("finding = %+v", f)
	}
}
