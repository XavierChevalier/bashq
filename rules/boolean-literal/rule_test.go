package booleanliteral

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestBooleanLiteral(t *testing.T) {
	checktest.Cases(t, "boolean-literal", "", []checktest.Case{
		{"[[ false ]] is true", "if [[ false ]]; then a; fi\n", "1:(top level)"},
		{"[ true ] and test false", "[ true ] && a\ntest false || b\n", "1:(top level) 2:(top level)"},
		{"flag run as a command", "verbose=false\nf() {\n  if $verbose; then echo; fi\n  \"${verbose}\" && echo\n}\n", "3:f 4:f"},
		{"comparison is the safe idiom", "verbose=false\n[[ $verbose == true ]] && echo\n[ \"$x\" = false ] && echo\n", ""},
		{"variable that holds other values", "cmd=false\ncmd=ls\n$cmd\n", ""},
		{"running the commands themselves", "if true; then a; fi\nfalse || b\n", ""},
		{"a string that is not a boolean", "[[ yes ]]\n", ""},
	})
}

func TestMessage(t *testing.T) {
	cases := []struct{ script, want string }{
		{"v=true\nif $v; then :; fi\n", "$v runs its value as a command: test it with [[ $v == true ]]"},
		{"test false && a\n", "test false is always true: a non-empty string; run the command, or compare a variable with = false"},
		{"[ true ] && a\n", "[ true ] is always true: a non-empty string; run the command, or compare a variable with = true"},
	}
	for _, tc := range cases {
		fs, _ := checktest.Findings(t, "boolean-literal", tc.script, "")
		if len(fs) != 1 || fs[0].Message != tc.want {
			t.Errorf("findings = %+v, want one with %q", fs, tc.want)
		}
	}
}
