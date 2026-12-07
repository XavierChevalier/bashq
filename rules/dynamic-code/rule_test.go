package dynamiccode

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDynamicCode(t *testing.T) {
	checktest.Cases(t, "dynamic-code", "", []checktest.Case{
		{"eval of a variable", "eval \"$cmd\"\n", "1:(top level)"},
		{"eval of a substitution", "f() {\n  eval \"$(ssh-agent -s)\"\n}\n", "2:f"},
		{"eval of a literal", "eval 'echo hi'\n", ""},
		{"bash -c of a variable", "bash -c \"$script\"\n", "1:(top level)"},
		{"sh -ec", "sh -ec \"cd $dir && make\"\n", "1:(top level)"},
		{"sudo bash -c", "sudo -u app bash -c \"$cmd\"\n", "1:(top level)"},
		{"bash -c of a literal with arguments", "bash -c 'echo \"$1\"' _ \"$value\"\n", ""},
		{"bash running a file", "bash \"$script\"\n", ""},
		{"eval in a string is text", "echo 'eval $x'\n", ""},
	})
}
