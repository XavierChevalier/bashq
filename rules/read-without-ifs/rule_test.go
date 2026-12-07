package readwithoutifs

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestReadWithoutIFS(t *testing.T) {
	checktest.Cases(t, "read-without-ifs", "", []checktest.Case{
		{"while read one line", "while read -r line; do echo \"$line\"; done < f\n", "1:(top level)"},
		{"in a pipe, in a function", "f() {\n  ls | while read -r name; do :; done\n}\n", "2:f"},
		{"IFS= prefix", "while IFS= read -r line; do :; done < f\n", ""},
		{"several variables split on purpose", "while read -r key value; do :; done < f\nwhile IFS=: read -r a b; do :; done < g\n", ""},
		{"read -a", "while read -ra parts; do :; done < f\n", ""},
		{"read outside a loop", "read -r answer\n", ""},
	})
}

func TestMessage(t *testing.T) {
	cases := []struct{ script, want string }{
		{"while read -r line; do :; done\n", "read trims the blanks around each line: write while IFS= read -r line"},
	}
	for _, tc := range cases {
		fs, _ := checktest.Findings(t, "read-without-ifs", tc.script, "")
		if len(fs) != 1 || fs[0].Message != tc.want {
			t.Errorf("findings = %+v, want one with %q", fs, tc.want)
		}
	}
}
