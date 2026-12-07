package functionsfirst

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionsFirst(t *testing.T) {
	checktest.Cases(t, "functions-first", "", []checktest.Case{
		{"function after code", "echo start\nf() { :; }\n", "2:f"},
		{"setup before functions", "#!/bin/bash\nset -eu\nreadonly A=1\nB=2\nsource lib.sh\ntrap 'rm -f x' EXIT\nf() { :; }\ng() { :; }\nf\n", ""},
		{"every function after", "f() { :; }\ncd /srv\ng() { :; }\nh() { :; }\n", "3:g 4:h"},
		{"nested functions are not top level", "f() {\n  g() { :; }\n}\necho x\n", ""},
	})
	fs, _ := checktest.Findings(t, "functions-first", "echo start\nf() {\n  :\n}\n", "")
	if f := fs[0]; f.Severity != "note" || f.EndLine != 4 || f.Message != "f is defined after code that runs (line 1): define the functions first, after the constants" {
		t.Errorf("finding = %+v", f)
	}
}
