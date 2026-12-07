package nestedcase

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestNestedCase(t *testing.T) {
	script := "f() {\n  case $1 in\n    a)\n      case $2 in\n        x) y ;;\n      esac\n      ;;\n  esac\n}\n"
	fs, got := checktest.Findings(t, "nested-case", script, "")
	if got != "4:f" || fs[0].Col != 7 || fs[0].Message != "case inside a case: move the inner one to a function" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "nested-case", "", []checktest.Case{
		{"cases one after the other", "case $1 in a) x ;; esac\ncase $2 in b) y ;; esac\n", ""},
		{"case in a function declared in a branch", "case $1 in\n  a)\n    g() { case $2 in b) y ;; esac; }\n    ;;\nesac\n", ""},
		{"three levels: each inner once", "case $1 in\n a)\n  case $2 in\n   b)\n    case $3 in c) z ;; esac\n    ;;\n  esac\n  ;;\nesac\n", "3:(top level) 5:(top level)"},
		{"in a subshell of a branch", "case $1 in\n  a) x=$(case $2 in b) echo y ;; esac) ;;\nesac\n", "2:(top level)"},
	})
}
