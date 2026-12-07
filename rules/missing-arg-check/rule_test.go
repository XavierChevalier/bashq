package missingargcheck

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestMissingArgCheck(t *testing.T) {
	checktest.Cases(t, "missing-arg-check", "", []checktest.Case{
		{"reads $1 unchecked", "greet() {\n  echo \"hello $1\"\n}\n", "2:greet"},
		{"${1:?}", "greet() {\n  local name=\"${1:?usage: greet <name>}\"\n  echo \"$1\"\n}\n", ""},
		{"default value", "greet() {\n  local name=\"${1:-world}\"\n}\n", ""},
		{"$# test", "greet() {\n  (( $# == 1 )) || return 2\n  echo \"$1\"\n}\n", ""},
		{"[[ -z $1 ]]", "greet() {\n  [[ -z $1 ]] && return 2\n  echo \"$1\"\n}\n", ""},
		{"[ -n \"$1\" ]", "greet() {\n  if [ -n \"$1\" ]; then echo \"$1\"; fi\n}\n", ""},
		{"[ \"x$1\" = \"x\" ]", "f() {\n  if [ \"x$1\" = \"x\" ]; then return 1; fi\n  echo \"$1\"\n}\n", ""},
		{"[ \"$1\" = \"\" ] and [[ $2 == '' ]]", "f() {\n  [ \"$1\" = \"\" ] && return 1\n  [[ $2 == '' ]] && return 1\n  echo \"$1$2\"\n}\n", ""},
		{"shift-based parsing", "parse() {\n  while [[ ${1:-} ]]; do echo \"$1\"; shift; done\n}\n", ""},
		{"$1 checked, $2 not", "f() {\n  local a=\"${1:?}\"\n  echo \"$2\"\n}\n", "3:f"},
		{"one finding per function", "f() {\n  echo \"$1\" \"$2\"\n}\n", "2:f"},
		{"no parameters read", "f() {\n  echo \"$@\"\n}\n", ""},
		{"nounset stops the script already", "#!/bin/bash\nset -u\nf() {\n  echo \"$1\"\n}\n", ""},
		{"nounset in the shebang", "#!/bin/bash -eu\nf() {\n  echo \"$1\"\n}\n", ""},
		{"an empty [ ] does not crash", "f() {\n  [ ]\n  echo \"$1\"\n}\n", "3:f"},
	})
	fs, _ := checktest.Findings(t, "missing-arg-check", "greet() {\n  echo \"hello $1\"\n}\n", "")
	if f := fs[0]; f.Col != 15 || f.Message != "greet reads $1 without checking that it was given: an empty value goes on silently; use ${1:?…}, a default ${1:-…}, or test $#" {
		t.Errorf("finding = %+v", f)
	}
}
