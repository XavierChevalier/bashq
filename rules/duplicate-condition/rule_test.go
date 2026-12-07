package duplicatecondition

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDuplicateCondition(t *testing.T) {
	checktest.Cases(t, "duplicate-condition", "", []checktest.Case{
		{"same test twice", "if [[ $a == x ]]; then b; elif [[ $a == y ]]; then c; elif [[ $a == x ]]; then d; fi\n", "1:(top level)"},
		{"on its own line", "f() {\n  if [ \"$1\" = a ]; then\n    b\n  elif [ \"$1\" = a ]; then\n    c\n  fi\n}\n", "4:f"},
		{"a command may answer differently", "if read -r x; then a; elif read -r x; then b; fi\n", ""},
		{"a substitution may differ", "if [[ $(date) == x ]]; then a; elif [[ $(date) == x ]]; then b; fi\n", ""},
		{"$RANDOM may differ, also bare in (( ))", "if (( RANDOM % 2 )); then a; elif (( RANDOM % 2 )); then b; fi\n", ""},
		{"an increment may differ", "if (( n++ == 1 )); then a; elif (( n++ == 1 )); then b; fi\n", ""},
		{"different tests", "if [[ $a == x ]]; then b; elif [[ $a == y ]]; then c; fi\n", ""},
		{"nested ifs are separate chains", "if [[ $a ]]; then if [[ $a ]]; then b; fi; fi\n", ""},
	})
}
