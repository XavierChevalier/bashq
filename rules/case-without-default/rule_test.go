package casewithoutdefault

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestCaseWithoutDefault(t *testing.T) {
	checktest.Cases(t, "case-without-default", "", []checktest.Case{
		{"argument with no default", "case \"$1\" in\n  start) a ;;\n  stop) b ;;\nesac\n", "1:(top level)"},
		{"in a function, braced", "f() {\n  case ${2} in a) b ;; esac\n}\n", "2:f"},
		{"a loop over the arguments", "for a in \"$@\"; do case $a in -v) v=1 ;; esac; done\n", ""},
		{"with a default", "case $1 in a) b ;; *) usage ;; esac\n", ""},
		{"default not last", "case $1 in *) usage ;; a) b ;; esac\n", ""},
		{"default among patterns", "case $1 in a) b ;; c|*) d ;; esac\n", ""},
		{"a variable is not an argument", "case $mode in a) b ;; esac\n", ""},
		{"$0 is the script", "case $0 in *.sh) a ;; esac\n", ""},
		{"quoted star is literal", "case $1 in '*') a ;; esac\n", "1:(top level)"},
		{"the output of a command on the argument", "case $(kind \"$1\") in a) b ;; esac\ncase `echo \"$1\" | tr A-Z a-z` in c) d ;; esac\n", ""},
	})
}
