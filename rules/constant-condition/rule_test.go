package constantcondition

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestConstantCondition(t *testing.T) {
	checktest.Cases(t, "constant-condition", "", []checktest.Case{
		{"literal string", "if [[ \"yes\" ]]; then a; fi\n", "1:(top level)"},
		{"-n and -z of literals", "f() {\n  [[ -n x ]] && a\n  [[ -z '' ]] && b\n}\n", "2:f 3:f"},
		{"literal comparisons", "[[ 1 -eq 1 ]] && a\n[ a = b ] && c\ntest 2 -gt 1 && d\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"arithmetic of numbers", "if (( 0 )); then a; fi\n(( 2 > 1 )) && b\n", "1:(top level) 2:(top level)"},
		{"if true and if false", "if true; then a; fi\nif ! false; then b; fi\n", "1:(top level) 2:(top level)"},
		{"a loop that never runs", "while false; do a; done\nuntil true; do b; done\nwhile (( 0 )); do c; done\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"endless loops are unbounded-loop's", "while true; do a; done\nuntil false; do b; done\nwhile (( 1 )); do c; done\nwhile :; do d; done\n", ""},
		{"true and false words are boolean-literal's", "[[ false ]] && a\n[ true ] && b\n", ""},
		{"with an expansion", "[[ -n $x ]] && a\n[[ $a == b ]] && c\n(( n > 1 )) && d\n[ \"$x\" = y ] && e\n", ""},
		{"file tests read the disk", "[[ -f /etc/passwd ]] && a\n[ -d /tmp ] && b\n", ""},
	})
}
