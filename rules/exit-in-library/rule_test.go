package exitinlibrary

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestExitInLibrary(t *testing.T) {
	checktest.Cases(t, "exit-in-library", "", []checktest.Case{
		{"exit in a library function", "lib::need() {\n  command -v \"$1\" >/dev/null || exit 1\n}\n", "2:lib::need"},
		{"return is fine", "lib::need() {\n  command -v \"$1\" >/dev/null || return 1\n}\n", ""},
		{"exit in a subshell", "lib::f() {\n  ( cd /x || exit 1; make )\n  v=$(cd /y || exit 1; pwd)\n}\n", ""},
		{"exit in a script is fine", "#!/bin/bash\ndie() {\n  echo \"$1\" >&2\n  exit 1\n}\n", ""},
		{"nested function", "lib::f() {\n  g() { exit 2; }\n}\n", "2:g"},
		{"top level exit is library-side-effects", "exit 0\n", ""},
		{"a script run with bash x.sh", "die() { exit 1; }\nmain() { die; }\nmain \"$@\"\n", ""},
	})
}
