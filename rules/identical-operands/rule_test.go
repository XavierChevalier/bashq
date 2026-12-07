package identicaloperands

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestIdenticalOperands(t *testing.T) {
	checktest.Cases(t, "identical-operands", "", []checktest.Case{
		{"comparison with itself", "[[ $a == $a ]]\n", "1:(top level)"},
		{"same test on both sides of &&", "f() {\n  [[ -n $x && -n $x ]] && echo\n}\n", "2:f"},
		{"[ and test", "[ \"$a\" = \"$a\" ]\ntest \"$b\" -eq \"$b\"\n[ \"$a\" = \"$b\" ]\n", "1:(top level) 2:(top level)"},
		{"arithmetic", "(( n - n ))\necho $(( a == a ))\n", "1:(top level) 2:(top level)"},
		{"tests joined by ||", "[[ -f $f ]] || [[ -f $f ]]\n", "1:(top level)"},
		{"commands may differ", "make || make\n", ""},
		{"different sides", "[[ $a == $b ]]\n(( a - b ))\n", ""},
		{"different unary tests", "[[ -t 0 && -t 1 ]]\n[[ $s == pass || -z $out ]]\n[[ $# -gt 0 && $1 != --* ]]\n", ""},
		{"different nested arithmetic", "(( (a + 1) - (b + 1) ))\n(( -a == -b ))\n", ""},
		{"same nested arithmetic", "(( (a + 1) - (a + 1) ))\n", "1:(top level)"},
		{"addition and product are fine", "(( a + a ))\n(( a * a ))\n", ""},
		{"random and substitutions differ", "(( RANDOM - RANDOM ))\n[[ $(date) == $(date) ]]\n", ""},
		{"two literals are constant-condition's", "if test yes = yes; then a; fi\n[[ x == x ]]\n", ""},
	})
}
