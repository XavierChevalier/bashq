package shadowedvariable

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestShadowedVariable(t *testing.T) {
	checktest.Cases(t, "shadowed-variable", "", []checktest.Case{
		{"caller's local hides the global a callee sets", "count=0\nbump() { count=$((count + 1)); }\nrun() {\n  local count=5\n  bump\n}\n", "4:run"},
		{"through another call, read in arithmetic", "verbose=1\nlog() { (( verbose )) && echo \"$1\"; }\nstep() { log x; }\nmain() {\n  local verbose\n  step\n}\n", "5:main"},
		{"a local named like a global is what local is for", "i=0\nf() {\n  local i\n  for i in a b; do :; done\n}\n", ""},
		{"the callee declares its own local", "count=0\nbump() { local count=1; echo $count; }\nrun() {\n  local count=5\n  bump\n}\n", ""},
		{"no such global", "bump() { count=1; }\nrun() {\n  local count\n  bump\n}\n", ""},
		{"declare -g is the global", "count=0\nbump() { echo $count; }\nrun() {\n  declare -g count=5\n  bump\n}\n", ""},
		{"a function not called from there", "count=0\nbump() { echo $count; }\nrun() {\n  local count=5\n}\nbump\n", ""},
	})
}

func TestMessage(t *testing.T) {
	cases := []struct{ script, want string }{
		{"count=0\nbump() { count=1; }\nrun() {\n  local count\n  bump\n}\n", "local count in run hides the global count that bump uses: rename one of them"},
	}
	for _, tc := range cases {
		fs, _ := checktest.Findings(t, "shadowed-variable", tc.script, "")
		if len(fs) != 1 || fs[0].Message != tc.want {
			t.Errorf("findings = %+v, want one with %q", fs, tc.want)
		}
	}
}
