package librarysideeffects

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestLibrarySideEffects(t *testing.T) {
	checktest.Cases(t, "library-side-effects", "", []checktest.Case{
		{"set in a library", "set -euo pipefail\nlib::f() { :; }\n", "1:(top level)"},
		{"definitions only", "# Helpers.\nreadonly LIB_DIR=/opt/lib\nLOG_LEVEL=info\ndeclare -A COLORS=([red]=31)\nexport PATH\nlib::f() { :; }\n", ""},
		{"sources other libraries", "source \"${LIB_DIR}/log.sh\"\n. ./net.sh\nlib::f() { :; }\n", ""},
		{"include guard", "[[ -n ${LIB_LOADED:-} ]] && return 0\nLIB_LOADED=1\nif [[ -n ${X:-} ]]; then return; fi\nlib::f() { :; }\n", ""},
		{"defaults with :", ": \"${LOG_LEVEL:=info}\"\nlib::f() { :; }\n", ""},
		{"shopt, cd, trap, exit and commands", "shopt -s extglob\ncd /srv\ntrap 'rm -f x' EXIT\nmkdir -p /var/cache/x\nexit 0\nlib::f() { :; }\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level) 5:(top level)"},
		{"a command inside an if", "if [[ -d /srv ]]; then cd /srv; fi\nlib::f() { :; }\n", "1:(top level)"},
		{"a script is not a library", "#!/bin/bash\nset -euo pipefail\nmain() { :; }\nmain \"$@\"\n", ""},
		{"no shebang and no function: a script run with bash x.sh", "set -e\necho hi\n", ""},
		{"no shebang, main \"$@\": a script run with bash x.sh", "set -e\nmain() { :; }\nmain \"$@\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "library-side-effects", "set -e\nlib::f() { :; }\n", "")
	if f := fs[0]; f.Message != "set runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = checktest.Findings(t, "library-side-effects", "mkdir -p /x\nlib::f() { :; }\n", "")
	if f := fs[0]; f.Message != "mkdir runs when a script sources this library: a library should only define functions and constants; move it into a function" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = checktest.Findings(t, "library-side-effects", "command -v jq >/dev/null || exit 0\nlib::f() { :; }\n", "")
	if f := fs[0]; f.Message != "exit runs when a script sources this library: it ends the run of every script that does; a library should only define functions and constants" {
		t.Errorf("message = %q", f.Message)
	}
}
