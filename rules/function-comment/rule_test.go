package functioncomment

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionComment(t *testing.T) {
	long := func(header string) string {
		return header + "f() {\n" + strings.Repeat("  echo x\n", 20) + "}\n"
	}
	checktest.Cases(t, "function-comment", "", []checktest.Case{
		{"short function needs none", "f() {\n  echo x\n}\n", ""},
		{"long without comment", long(""), "1:f"},
		{"long with a comment", long("# Prints x twenty times.\n"), ""},
		{"multi-line comment", long("# Prints x.\n# Twenty times.\n"), ""},
		{"blank line in between", long("# Prints x.\n\n"), "3:f"},
		{"directive alone is no comment", long("# shellcheck disable=SC2034\n"), "2:f"},
		{"comment above a directive", long("# Prints x.\n# shellcheck disable=SC2034\n"), ""},
		{"trailing comment of the previous line", long("echo hi # done\n"), "2:f"},
	})
	fs, _ := checktest.Findings(t, "function-comment", long(""), "")
	if f := fs[0]; f.Value != 22 || f.Max != 20 || !strings.HasPrefix(f.Message, "f is 22 lines long and has no comment above it") {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.Findings(t, "function-comment", "f() {\n  echo x\n}\n", "rules:\n  function-comment: {max: 2}\n"); got != "1:f" {
		t.Errorf("max 2: %q", got)
	}
}
