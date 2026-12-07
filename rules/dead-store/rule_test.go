package deadstore

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDeadStore(t *testing.T) {
	checktest.Cases(t, "dead-store", "", []checktest.Case{
		{"reassigned at once", "f() {\n  local n\n  n=1\n  n=2\n  echo \"$n\"\n}\n", "3:f"},
		{"local with a value", "f() {\n  local n=1\n  n=2\n}\n", "2:f"},
		{"other assignments in between", "a=1\nb=2\na=3\n", "1:(top level)"},
		{"read in between", "a=1\necho \"$a\"\na=2\n", ""},
		{"a command in between may read it", "a=1\nf\na=2\n", ""},
		{"new value reads the old one", "a=1\na=$((a + 1))\na=\"${a}x\"\n", ""},
		{"arithmetic read in between", "a=1\nb=$(( a * 2 ))\na=3\n", ""},
		{"command substitution may read it", "a=1\na=$(f)\n", ""},
		{"append keeps the value", "a=x\na+=y\n", ""},
		{"array element", "a[0]=1\na[0]=2\n", ""},
		{"special variable", "SECONDS=0\nSECONDS=5\n", ""},
		{"indirection", "a=1\nb=${!c}\na=2\n", ""},
		{"empty initialisation then substitution is a style", "f() {\n  local out=\"\"\n  out=$(cmd)\n}\n", ""},
		{"different blocks", "a=1\nif x; then a=2; fi\n", ""},
		{"inside a branch", "if x; then\n  a=1\n  a=2\nfi\n", "2:(top level)"},
		{"declare -n is not a plain store", "f() {\n  declare -n r=x\n  r=2\n}\n", ""},
	})
	fs, _ := checktest.Findings(t, "dead-store", "a=1\na=2\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "the value of a is overwritten before it is read: remove this assignment" {
		t.Errorf("finding = %+v", f)
	}
}
