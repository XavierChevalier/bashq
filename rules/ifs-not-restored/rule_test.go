package ifsnotrestored

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestIFSNotRestored(t *testing.T) {
	checktest.Cases(t, "ifs-not-restored", "", []checktest.Case{
		{"IFS changed for the script", "IFS=,\nread -r a b <<< \"$x\"\n", "1:(top level)"},
		{"in a function without local", "f() {\n  IFS=:\n  echo $PATH\n}\n", "2:f"},
		{"local IFS", "f() {\n  local IFS=:\n  echo $PATH\n}\n", ""},
		{"restored from a saved value", "old=$IFS\nIFS=,\nread -r a b\nIFS=$old\n", ""},
		{"unset IFS", "f() {\n  IFS=,\n  read -r a b\n  unset IFS\n}\n", ""},
		{"default value back", "IFS=,\nset -- $x\nIFS=$' \\t\\n'\n", ""},
		{"prefix of a command", "IFS=, read -r a b\n", ""},
		{"strict mode at the top", "set -euo pipefail\nIFS=$'\\n\\t'\n", ""},
		{"strict mode value in a function", "f() {\n  IFS=$'\\n\\t'\n}\n", "2:f"},
		{"in a subshell", "( IFS=,; echo $x )\n", ""},
		{"restored before is no restore", "IFS=$old\nIFS=,\n", "2:(top level)"},
	})
}
