package arithmeticerrexit

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestArithmeticErrexit(t *testing.T) {
	checktest.Cases(t, "arithmetic-errexit", "", []checktest.Case{
		{"post-increment under set -e", "#!/bin/bash\nset -e\ni=0\n(( i++ ))\n", "4:(top level)"},
		{"in a function, loop, let", "#!/bin/bash\nset -euo pipefail\nf() {\n  for x in a; do\n    (( n = 0 ))\n    let count--\n  done\n}\n", "5:f 6:f"},
		{"errexit from the shebang", "#!/bin/bash -e\n(( total - 1 ))\n", "2:(top level)"},
		{"without set -e nothing stops", "#!/bin/bash\n(( i++ ))\n", ""},
		{"comparisons are asserts", "set -e\n(( a < b ))\n(( x && y ))\n(( !done ))\n", ""},
		{"pre-increment and non-zero literal", "set -e\n(( ++i ))\n(( 1 ))\n", ""},
		{"in a list or a condition", "set -e\n(( i++ )) || true\nif (( n - 1 )); then :; fi\n", ""},
		{"turned off again", "set -e\nset +e\n(( i++ ))\n", ""},
	})
}
