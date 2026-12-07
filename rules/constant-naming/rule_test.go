package constantnaming

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestConstantNaming(t *testing.T) {
	checktest.Cases(t, "constant-naming", "", []checktest.Case{
		{"lowercase readonly", "readonly max_tries=3\n", "1:(top level)"},
		{"uppercase", "readonly MAX_TRIES=3\nexport APP_HOME=/srv\ndeclare -r X=1\ndeclare -x Y=2\n", ""},
		{"export", "export appHome=/srv\n", "1:(top level)"},
		{"declare -r and -x", "declare -r maxTries=3\ntypeset -x appHome\ndeclare -ri n=1\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"plain declare is no constant", "declare counter=0\n", ""},
		{"local -r is a local constant", "f() {\n  local -r max=3\n  declare -r limit=2\n}\n", ""},
		{"readonly in a function is global", "f() {\n  readonly maxTries=3\n  export outDir\n  declare -gr seenCount=1\n}\n", "2:f 3:f 4:f"},
		{"each name", "readonly A=1 b=2 C=3\n", "1:(top level)"},
		{"export -f exports a function", "my_func() { :; }\nexport -f my_func\nreadonly -f my_func\n", ""},
	})
	fs, _ := checktest.Findings(t, "constant-naming", "readonly max_tries=3\n", "")
	if f := fs[0]; f.Col != 10 || f.Message != "constant name max_tries does not match ^[A-Z_][A-Z0-9_]*$" {
		t.Errorf("finding = %+v", f)
	}
}
