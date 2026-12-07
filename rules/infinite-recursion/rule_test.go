package infiniterecursion

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestInfiniteRecursion(t *testing.T) {
	checktest.Cases(t, "infinite-recursion", "", []checktest.Case{
		{"unconditional self call", "f() {\n  echo x\n  f \"$@\"\n}\n", "3:f"},
		{"first statement", "loop() { loop; }\n", "1:loop"},
		{"guarded by a return", "countdown() {\n  [[ $1 -le 0 ]] && return\n  countdown $(( $1 - 1 ))\n}\n", ""},
		{"guarded by an if exit", "f() {\n  if [[ -z $1 ]]; then exit 0; fi\n  f\n}\n", ""},
		{"inside a condition", "f() {\n  if [[ $1 ]]; then f; fi\n  [[ $2 ]] && f\n}\n", ""},
		{"in a loop", "f() {\n  for d in */; do (cd \"$d\" && f); done\n}\n", ""},
		{"a return in a nested function does not guard", "f() {\n  g() { return; }\n  f\n}\n", "3:f"},
		{"background", "f() {\n  sleep 1\n  f &\n}\n", ""},
	})
}

func TestMessage(t *testing.T) {
	cases := []struct{ script, want string }{
		{"f() { f; }\n", "f calls itself on every path: it never stops; return before the call when the work is done"},
	}
	for _, tc := range cases {
		fs, _ := checktest.Findings(t, "infinite-recursion", tc.script, "")
		if len(fs) != 1 || fs[0].Message != tc.want {
			t.Errorf("findings = %+v, want one with %q", fs, tc.want)
		}
	}
}
