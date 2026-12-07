package aliasinscript

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestAliasInScript(t *testing.T) {
	checktest.Cases(t, "alias-in-script", "", []checktest.Case{
		{"alias", "alias ll='ls -l'\n", "1:(top level)"},
		{"in a function", "f() {\n  alias g=\"git status\"\n}\n", "2:f"},
		{"listing aliases is not defining", "alias\nalias ll\nunalias ll\n", ""},
		{"alias in a string", "echo \"alias x=y\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "alias-in-script", "alias ll='ls -l'\n", "")
	if f := fs[0]; f.Message != "alias ll: a script does not expand aliases by default; define a function" {
		t.Errorf("finding = %+v", f)
	}
}
