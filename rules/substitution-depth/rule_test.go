package substitutiondepth

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSubstitutionDepth(t *testing.T) {
	fs, got := checktest.Findings(t, "substitution-depth", "f() {\n  x=$(a \"$(b \"$(c)\")\")\n}\n", "")
	if got != "2:f" || fs[0].Value != 3 || fs[0].Message != "command substitutions nested 3 deep: give the inner results a name (max 2)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "substitution-depth", "", []checktest.Case{
		{"two is the max", "x=$(a \"$(b)\")\n", ""},
		{"siblings do not add up", "x=$(a \"$(b)\" \"$(c)\" \"$(d)\")\n", ""},
		{"process substitution and backticks", "diff <(a \"$(b `c`)\") x\n", "1:(top level)"},
		{"the deepest branch counts", "x=$(a \"$(b)\" \"$(c \"$(d)\")\")\n", "1:(top level)"},
	})
}
