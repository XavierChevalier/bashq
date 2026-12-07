package stringasarray

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestStringAsArray(t *testing.T) {
	checktest.Cases(t, "string-as-array", "", []checktest.Case{
		{"options in a string", "opts=\"-a -v --delete\"\nrsync $opts src dst\n", "2:(top level)"},
		{"local", "f() {\n  local flags='-x -e'\n  bash ${flags} script.sh\n}\n", "3:f"},
		{"quoted expansion is one word", "opts=\"-a -v\"\nrsync \"$opts\" src dst\n", ""},
		{"no option", "hosts=\"web1 web2\"\nping $hosts\n", ""},
		{"single word", "opt=-v\nrsync $opt src\n", ""},
		{"array", "opts=(-a -v)\nrsync \"${opts[@]}\" src\n", ""},
		{"expansion with an operator", "opts=\"-a -v\"\nrsync ${opts:-} src\n", ""},
		{"value from elsewhere", "opts=\"$1 -v\"\nrsync $opts src\n", ""},
		{"as the command", "cmd=\"ls -l\"\n$cmd\n", "2:(top level)"},
	})
	if fs, _ := checktest.Findings(t, "string-as-array", "cmd=\"ls -l\"\n$cmd /srv\n", ""); fs[0].Message != "$cmd splits a string into a command and its options: make it an array, cmd=(…), and run \"${cmd[@]}\"" {
		t.Errorf("command message = %q", fs[0].Message)
	}
	fs, _ := checktest.Findings(t, "string-as-array", "opts=\"-a -v\"\nrsync $opts src\n", "")
	if f := fs[0]; f.Col != 7 || f.Message != "$opts splits a string of options into words: make it an array, opts=(…), and pass \"${opts[@]}\"" {
		t.Errorf("finding = %+v", f)
	}
}
