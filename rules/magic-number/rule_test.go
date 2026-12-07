package magicnumber

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestMagicNumber(t *testing.T) {
	checktest.Cases(t, "magic-number", "", []checktest.Case{
		{"arithmetic comparison", "(( tries > 5 ))\n", "1:(top level)"},
		{"small numbers", "(( i += 1 ))\n(( n % 2 == 0 ))\n(( x > -1 ))\n", ""},
		{"named by an assignment", "(( max = 30 ))\nlet limit=40\n", ""},
		{"computed", "echo $(( secs / 60 ))\nlet n=x*8\n", "1:(top level) 2:(top level)"},
		{"quoted let", "let 'n = x * 8'\nlet \"m = y + 9\" \"k = 5\"\nlet \"$v\"\n", "1:(top level) 2:(top level)"},
		{"c-style loop", "for ((i = 0; i < 10; i++)); do :; done\n", "1:(top level)"},
		{"test comparison", "[[ $n -ge 30 ]]\n[ \"$n\" -lt 7 ]\ntest $n -eq 9\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"string comparison is no number", "[[ $v == 42 ]]\n", ""},
		{"argument count", "[[ $# -ge 3 ]]\n[ \"$#\" -eq 4 ]\n", ""},
		{"exit status", "[ \"$?\" -eq \"5\" ]\n[[ $? -ge 128 ]]\n(( $? == 3 ))\n", ""},
		{"commands and statuses", "sleep 5\nexit 3\nhead -n 20 f\n", ""},
		{"array index", "echo \"${a[3]}\"\na[4]=x\n", ""},
		{"constants", "readonly MAX=30\n(( n > MAX ))\n", ""},
	})
	fs, _ := checktest.Findings(t, "magic-number", "(( tries > 5 ))\n", "")
	if f := fs[0]; f.Severity != "note" || f.Col != 12 || f.Message != "5 is a magic number: name it with a readonly constant" {
		t.Errorf("finding = %+v", f)
	}
}
