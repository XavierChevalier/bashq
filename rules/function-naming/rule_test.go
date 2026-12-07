package functionnaming

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionNaming(t *testing.T) {
	checktest.Cases(t, "function-naming", "", []checktest.Case{
		{"snake case", "do_it() { :; }\n_private() { :; }\nv2() { :; }\n", ""},
		{"namespace", "deploy::main() { :; }\nlib::sub::run_all() { :; }\n", ""},
		{"camel case", "doIt() { :; }\n", "1:doIt"},
		{"dashes", "do-it() { :; }\n", "1:do-it"},
		{"function keyword", "function DoIt { :; }\n", "1:DoIt"},
		{"dots", "lib.run() { :; }\n", "1:lib.run"},
	})
	fs, _ := checktest.Findings(t, "function-naming", "doIt() { :; }\n", "")
	if fs[0].Message != "function name doIt does not match ^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$" {
		t.Errorf("message = %q", fs[0].Message)
	}
	if _, got := checktest.Findings(t, "function-naming", "doIt() { :; }\ndo_it() { :; }\n", "rules:\n  function-naming: {pattern: '^[a-z][A-Za-z]*$'}\n"); got != "2:do_it" {
		t.Errorf("custom pattern: %q", got)
	}
	for _, bad := range []string{"rules:\n  function-naming: {pattern: '('}\n", "rules:\n  file-length: {pattern: 'x'}\n"} {
		if _, err := check.Resolve(checktest.Config(t, bad)); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}
