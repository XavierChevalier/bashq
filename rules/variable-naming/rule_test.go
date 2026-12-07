package variablenaming

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
	_ "github.com/XavierChevalier/bashq/rules/constant-naming" // its pattern tells the globals apart
)

func TestVariableNaming(t *testing.T) {
	checktest.Cases(t, "variable-naming", "", []checktest.Case{
		{"camel case local", "f() {\n  local myVar=1\n}\n", "2:f"},
		{"snake case", "f() {\n  local my_var=1 _x n2\n  declare a\n  typeset b\n}\n", ""},
		{"shell variables made local", "f() {\n  local IFS=, OPTIND LC_ALL=C PATH TMOUT\n}\n", ""},
		{"globals are not locals", "f() {\n  export Out=1\n  readonly Max=2\n  declare -g Seen=3\n}\n", ""},
		{"a local constant may be uppercase", "f() {\n  local -r MAX_TRIES=3\n  declare -r -i LIMIT=2\n}\n", ""},
		{"a local constant may be lowercase", "f() {\n  local -r max_tries=3\n}\n", ""},
		{"a local constant in camel case", "f() {\n  local -r maxTries=3\n}\n", "2:f"},
		{"an exported local is still a local", "f() {\n  declare -x hostName\n  local -x userName\n}\n", "2:f 3:f"},
		{"an exported local may be named like either", "f() {\n  declare -x host_name\n  local -x NO_COLOR=1\n}\n", ""},
		{"top level is not a local", "myVar=1\ndeclare otherVar\n", ""},
		{"nested function reported once", "f() {\n  g() {\n    local badName\n  }\n}\n", "3:g"},
	})
	fs, _ := checktest.Findings(t, "variable-naming", "f() {\n  local myVar=1\n}\n", "")
	if f := fs[0]; f.Col != 9 || f.Severity != "warning" || f.Message != "variable name myVar does not match ^[a-z_][a-z0-9_]*$" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.Findings(t, "variable-naming", "f() {\n  local myVar my_var\n}\n", "rules:\n  variable-naming: {pattern: '^[a-z][A-Za-z]*$'}\n"); got != "2:f" {
		t.Errorf("custom pattern: %q", got)
	}
}
