package mainfunction

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestMainFunction(t *testing.T) {
	body := strings.Repeat("echo step\n", 55)
	checktest.Cases(t, "main-function", "", []checktest.Case{
		{"long script with top-level code", "#!/bin/bash\n" + body, "1:"},
		{"short script", "#!/bin/bash\n" + strings.Repeat("echo step\n", 40), ""},
		{"main called last", "#!/bin/bash\nset -euo pipefail\nreadonly A=1\nB=2\nsource lib.sh\nmain() {\n" + body + "}\nmain \"$@\"\n", ""},
		{"guarded main", "#!/bin/bash\nmain() {\n" + body + "}\n[[ \"${BASH_SOURCE[0]}\" == \"$0\" ]] && main \"$@\"\n", ""},
		{"if-guarded main", "#!/bin/bash\nmain() {\n" + body + "}\nif [[ \"${BASH_SOURCE[0]}\" == \"$0\" ]]; then\n  main \"$@\"\nfi\n", ""},
		{"code before main", "#!/bin/bash\ncd /srv\nmain() {\n" + body + "}\nmain \"$@\"\n", "1:"},
		{"a library has no main", strings.Repeat("echo step\n", 60), ""},
	})
	fs, _ := checktest.Findings(t, "main-function", "#!/bin/bash\n"+body, "")
	if f := fs[0]; f.Value != 56 || f.Max != 50 || f.Function != "" ||
		f.Message != "script is 56 lines long and runs its code at the top level: move it into a main function, called last with main \"$@\" (max 50)" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.Findings(t, "main-function", "#!/bin/bash\n"+body, "rules:\n  main-function: {max: 56}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
}
