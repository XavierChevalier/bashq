package globalvariables

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestGlobalVariables(t *testing.T) {
	var b strings.Builder
	for i := range 21 {
		b.WriteString("v" + string(rune('a'+i)) + "=1\n")
	}
	fs, got := checktest.Findings(t, "global-variables", b.String(), "")
	if got != "1:" || fs[0].Value != 21 || fs[0].Message != "file has 21 global variables: pass values as arguments, or make the constants readonly (max 20)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	count := func(script string) int {
		t.Helper()
		fs, _ := checktest.Findings(t, "global-variables", script, "rules:\n  global-variables: {max: 1}\n")
		if len(fs) == 0 {
			return 0 // at or under 1
		}
		return fs[0].Value
	}
	cases := []struct {
		name   string
		script string
		want   int
	}{
		{"each name once", "a=1\na=2\nb=3\n", 2},
		{"declare, export, typeset, for", "declare a=1\nexport b=2\ntypeset c\nfor d in x; do :; done\n", 4},
		{"readonly is a constant", "readonly A=1 B=2\ndeclare -r C=3\nd=4\ne=5\n", 2},
		{"made readonly later", "a=1\nreadonly a\nb=2\nc=3\n", 2},
		{"made readonly in a function", "a=1\nb=2\nc=3\nd=4\ninit() { readonly a b; }\n", 2},
		{"a local made readonly is not the global", "a=1\nb=2\nc=3\nf() {\n  local a=0\n  readonly a\n}\n", 3},
		{"declare -g in a function", "f() {\n  declare -g seen=1 count=0\n  local x=1\n  y=2\n}\nz=1\n", 3},
		{"subshells do not count", "( a=1; b=2 )\nx=$(c=3; echo)\nd=1\ne=2\n", 3},
		{"prefix assignments do not count", "LC_ALL=C sort f\nIFS=, read -r a\nb=1\nc=2\n", 2},
	}
	for _, tc := range cases {
		if got := count(tc.script); got != tc.want {
			t.Errorf("%s: %d globals, want %d", tc.name, got, tc.want)
		}
	}
}
