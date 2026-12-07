package selfassignment

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSelfAssignment(t *testing.T) {
	checktest.Cases(t, "self-assignment", "", []checktest.Case{
		{"plain", "x=$x\n", "1:(top level)"},
		{"braced and quoted", "f() {\n  x=\"${x}\"\n  y=${y} z=\"$z\"\n}\n", "2:f 3:f 3:f"},
		{"default value", "x=${x:-d}\n", ""},
		{"other variable", "x=$y\n", ""},
		{"local copies into a new scope", "f() {\n  local x=$x\n}\nexport PATH=$PATH\n", ""},
		{"append", "x+=$x\n", ""},
		{"prefix of a command", "x=$x cmd\n", ""},
		{"more than the expansion", "x=\"$x/bin\"\n", ""},
	})
}
