package functionparameters

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionParameters(t *testing.T) {
	checktest.Cases(t, "function-parameters", "", []checktest.Case{
		{"five is the max", "f() {\n  echo \"$1 $2 $3 $4 $5\"\n}\n", ""},
		{"six", "f() {\n  echo \"$1\" \"${6}\"\n}\n", "1:f"},
		{"braces past nine", "f() {\n  echo \"${12}\"\n}\n", "1:f"},
		{"in a command substitution", "f() {\n  x=$(echo \"$7\")\n}\n", "1:f"},
		{"$0, $@, $# are not parameters", "f() {\n  echo \"$0\" \"$@\" \"$#\"\n}\n", ""},
		{"nested function counts for itself", "f() {\n  g() { echo \"$9\"; }\n  echo \"$1\"\n}\n", "2:g"},
		{"top level reads the script's arguments", "echo \"$9\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "function-parameters", "f() {\n  echo \"$7\"\n}\n", "")
	if f := fs[0]; f.Value != 7 || f.EndLine != 3 || f.Message != "f takes 7 positional parameters (max 5)" {
		t.Errorf("finding = %+v", f)
	}
}
