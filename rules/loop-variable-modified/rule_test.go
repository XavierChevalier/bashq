package loopvariablemodified

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestLoopVariableModified(t *testing.T) {
	checktest.Cases(t, "loop-variable-modified", "", []checktest.Case{
		{"assigned in the body", "for f in *.txt; do\n  f=${f%.txt}\n  echo \"$f\"\ndone\n", "2:(top level)"},
		{"read, arithmetic, nested loop", "f() {\n  for x in 1 2; do\n    read -r x\n    (( x++ ))\n    for x in a; do :; done\n  done\n}\n", "3:f 4:f 5:f"},
		{"another variable", "for f in *; do\n  g=${f%.txt}\ndone\n", ""},
		{"in a subshell nothing changes", "for f in *; do\n  ( f=x )\n  y=$(f=z; echo)\ndone\n", ""},
		{"a c-style loop counter is the loop's", "for ((i = 0; i < 3; i++)); do :; done\n", ""},
		{"after the loop", "for f in a; do :; done\nf=x\n", ""},
		{"a local of the loop variable is the same variable", "g() {\n  for f in a.txt b.txt; do\n    local f=${f%.txt}\n    local f\n  done\n}\n", "3:g 4:g"},
		{"a local before the loop, declare -p in it", "g() {\n  local f\n  for f in a; do\n    declare -p f\n    local g=$f\n  done\n}\n", ""},
	})
}
