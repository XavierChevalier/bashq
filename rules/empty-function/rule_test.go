package emptyfunction

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestEmptyFunction(t *testing.T) {
	checktest.Cases(t, "empty-function", "", []checktest.Case{
		{"colon body", "f() { :; }\n", "1:f"},
		{"real code", "f() { echo hi; }\n", ""},
		{"return alone", "f() {\n  return\n}\n", "1:f"},
		{"return 0 and true", "f() {\n  true\n  return 0\n}\n", "1:f"},
		{"return 1 is a behaviour", "f() { return 1; }\n", ""},
		{"subshell body", "f() ( : )\n", "1:f"},
		{"colon with an argument does something", "f() { : \"${X:=1}\"; }\n", ""},
		{"a comment in the body says why", "f() {\n  # plugins override it\n  :\n}\ng() {\n  : # plugins override it\n}\nh() {\n  :\n  # plugins override it\n}\n", ""},
		{"a comment above is no reason", "# Runs before the deploy.\nf() {\n  :\n}\n", "2:f"},
	})
	fs, _ := checktest.Findings(t, "empty-function", "g() {\n  :\n}\n", "")
	if f := fs[0]; f.Function != "g" || f.Message != "g does nothing: remove it, or say why in a comment" {
		t.Errorf("finding = %+v", f)
	}
}
