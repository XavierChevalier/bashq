package toomanyreturns

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTooManyReturns(t *testing.T) {
	six := "f() {\n" + strings.Repeat("  [[ -n $a ]] || return 1\n", 5) + "  exit 0\n}\n"
	fs, got := checktest.Findings(t, "too-many-returns", six, "")
	if got != "1:f" || fs[0].Value != 6 || fs[0].Message != "f has 6 return and exit statements (max 5)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "too-many-returns", "", []checktest.Case{
		{"five is the max", "f() {\n" + strings.Repeat("  return 1\n", 5) + "}\n", ""},
		{"nested function counts for itself", "f() {\n  g() {\n" + strings.Repeat("    return 1\n", 6) + "  }\n  return 0\n}\n", "2:g"},
		{"top level is not a function", strings.Repeat("exit 1\n", 9), ""},
		{"words in strings do not count", "f() {\n  echo return exit return exit return exit\n}\n", ""},
	})
}
