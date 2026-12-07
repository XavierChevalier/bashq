package errtrapwithouterrtrace

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestErrTrapWithoutErrtrace(t *testing.T) {
	const trap = "trap 'echo \"failed at line $LINENO\" >&2' ERR\n"
	checktest.Cases(t, "err-trap-without-errtrace", "", []checktest.Case{
		{"a function", "#!/bin/bash\nset -eu\n" + trap + "build() {\n  make\n}\nbuild\n", "3:(top level)"},
		{"ERR and EXIT, in any order", "trap cleanup EXIT ERR\nf() {\n  make\n}\nf\n", "1:(top level)"},
		{"err in lower case", "trap 'echo failed' err\nf() {\n  make\n}\nf\n", "1:(top level)"},
		{"a function declared before the trap", "f() {\n  make\n}\n" + trap + "f\n", "4:(top level)"},
		{"the first trap only", trap + trap + "f() { make; }\nf\n", "1:(top level)"},
		{"set -E", "set -E\n" + trap + "f() { make; }\nf\n", ""},
		{"set -Eeuo pipefail", "set -Eeuo pipefail\n" + trap + "f() { make; }\nf\n", ""},
		{"set -eE", "set -eE\n" + trap + "f() { make; }\nf\n", ""},
		{"set -o errtrace", "set -euo pipefail -o errtrace\n" + trap + "f() { make; }\nf\n", ""},
		{"set +E turns it off", "set +E\n" + trap + "f() { make; }\nf\n", "2:(top level)"},
		{"set -o pipefail is not errtrace", "set -eo pipefail\n" + trap + "f() { make; }\nf\n", "2:(top level)"},
		{"set -- -E sets the arguments", "set -- -E\n" + trap + "f() { make; }\nf\n", "2:(top level)"},
		{"shopt -s -o errtrace", "shopt -s -o errtrace\n" + trap + "f() { make; }\nf\n", ""},
		{"errtrace in the shebang", "#!/bin/bash -eE\n" + trap + "f() { make; }\nf\n", ""},
		{"errtrace in an env -S shebang", "#!/usr/bin/env -S bash -Eeuo pipefail\n" + trap + "f() { make; }\nf\n", ""},
		{"errtrace in a function", "main() {\n  set -Eeuo pipefail\n  " + trap + "  build\n}\nbuild() { make; }\nmain\n", ""},
		{"trap - ERR resets", "trap - ERR\nf() { make; }\nf\n", ""},
		{"trap '' ERR ignores", "trap '' ERR\nf() { make; }\nf\n", ""},
		{"trap ERR alone resets", "trap ERR\nf() { make; }\nf\n", ""},
		{"a number resets", "trap 2 ERR\nf() { make; }\nf\n", ""},
		{"an action in a variable", "trap \"$on_error\" ERR\nf() { make; }\nf\n", ""},
		{"a trap on EXIT only", "trap cleanup EXIT\nf() { make; }\nf\n", ""},
		{"a trap in a subshell", "(\n  " + trap + "  make\n)\nf() { make; }\nf\n", ""},
		{"no function, no subshell", trap + "cp a b\nmake\n", ""},
		{"the handler is the only function", "on_error() {\n  echo \"failed at line $1\" >&2\n}\ntrap 'on_error $LINENO' ERR\ncp a b\n", ""},
		{"a function only the handler calls", "cleanup() { rm -f \"$tmp\"; }\non_error() { cleanup; exit 1; }\ntrap on_error ERR\ncp a b\n", ""},
		{"a function the handler and the script call", "cleanup() { rm -f \"$tmp\"; }\non_error() { cleanup; exit 1; }\ntrap on_error ERR\ncleanup\n", "3:(top level)"},
		{"the EXIT handler", "cleanup() { rm -f \"$tmp\"; }\ntrap cleanup EXIT\n" + trap + "cp a b\n", ""},
		{"the function that sets the trap", "main() {\n  " + trap + "  cp a b\n}\nmain \"$@\"\n", ""},
		{"the function that sets the trap and has a $( … )", "main() {\n  " + trap + "  echo \"$(date; hostname)\"\n}\nmain \"$@\"\n", "2:main"},
		{"the function that sets the trap and another one", "main() {\n  " + trap + "  build\n}\nbuild() { make; }\nmain \"$@\"\n", "2:main"},
		{"a function that calls the one that sets the trap", "setup() {\n  " + trap + "}\nmain() {\n  setup\n  cp a b\n}\nmain\n", ""},
		{"a $( … ) of several commands", trap + "version=$(git fetch; git describe)\n", "1:(top level)"},
		{"a $( … ) in an argument", trap + "echo \"built $(git describe)\"\n", "1:(top level)"},
		{"local v=$( … ) hides its status", "main() {\n  " + trap + "  local v=$(git describe)\n}\nmain\n", "2:main"},
		{"x=$( … ) of one command", trap + "version=$(git describe)\ntmp=\"$(mktemp -d)\"\n", ""},
		{"x=$( … ) of a list", trap + "dir=$(cd \"$1\" && pwd)\n", ""},
		{"two $( … ) in an assignment", trap + "v=$(git describe)$(date)\n", "1:(top level)"},
		{"array=( $( … ) )", trap + "files=($(ls))\n", ""},
		{"a $( … ) in a condition", trap + "if [[ $(uname; true) == Linux ]]; then echo linux; fi\nwhile [[ -z $(ls; true) ]]; do sleep 1; done\n[[ $(id -u; true) == 0 ]] || exit 1\n", ""},
		{"a $( … ) after && runs under the trap", trap + "true && echo \"$(git describe)\"\n", "1:(top level)"},
		{"a $( … ) before the trap", "echo \"$(git describe)\"\n" + trap + "cp a b\n", ""},
		{"a $( … ) of a command that does not fail", trap + "cd \"$(dirname \"$0\")\"\necho \"[$(date +%T)] start on $(uname -s)\"\n", ""},
		{"a $( … ) in the trap command", "trap \"echo started $(date) failed\" ERR\ncp a b\n", ""},
		{"a subshell of several commands", trap + "(\n  cd build\n  make\n)\n", "1:(top level)"},
		{"a subshell of one list", trap + "( cd build && make )\n", ""},
		{"a subshell in a pipeline", trap + "( cd build && make ) | tee log\n", "1:(top level)"},
		{"a loop in a pipeline", trap + "ls | while read -r f; do rm \"$f\"; done\n", "1:(top level)"},
		{"a simple pipeline", trap + "ls | grep x\n", ""},
		{"a process substitution", trap + "diff <(ls a) <(ls b)\n", "1:(top level)"},
		{"an sh script", "#!/bin/sh\n" + trap + "f() { make; }\nf\n", ""},
		{"a zsh script", "#!/usr/bin/env zsh\n" + trap + "f() { make; }\nf\n", ""},
		{"a bash script through env", "#!/usr/bin/env bash\n" + trap + "f() { make; }\nf\n", "2:(top level)"},
	})
	fs, _ := checktest.Findings(t, "err-trap-without-errtrace", "#!/bin/bash\nset -euo pipefail\nf() {\n  make\n}\n  "+trap+"f\n", "")
	if len(fs) != 1 {
		t.Fatalf("findings = %+v", fs)
	}
	if f := fs[0]; f.Line != 6 || f.Col != 3 || f.Severity != "warning" ||
		f.Message != "trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace)" {
		t.Errorf("finding = %+v", f)
	}
}

func TestErrTrapWithoutErrtraceProject(t *testing.T) {
	const trap = "trap 'echo \"failed at line $LINENO\" >&2' ERR\n"
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a function of a sourced library", map[string]string{
			"run.sh":     "#!/bin/bash\nsource lib/log.sh\n" + trap + "log::info start\n",
			"lib/log.sh": "log::info() { echo \"$*\" >&2; }\n",
		}, "run.sh:3:(top level)"},
		{"a function of the script that sources the trap", map[string]string{
			"run.sh":        "#!/bin/bash\nsource lib/strict.sh\nbuild() { make; }\nbuild\n",
			"lib/strict.sh": "set -euo pipefail\n" + trap,
		}, "lib/strict.sh:2:(top level)"},
		{"a script function that calls the library function setting the trap", map[string]string{
			"run.sh":        "#!/bin/bash\nsource lib/errors.sh\nmain() {\n  errors::install\n  cp a b\n}\nmain\n",
			"lib/errors.sh": "errors::install() {\n  " + trap + "}\n",
		}, ""},
		{"errtrace in a sourced library", map[string]string{
			"run.sh":        "#!/bin/bash\nsource lib/strict.sh\n" + trap + "f() { make; }\nf\n",
			"lib/strict.sh": "set -Eeuo pipefail\n",
		}, ""},
		{"errtrace in the script that sources the library", map[string]string{
			"run.sh":        "#!/bin/bash\nset -Eeuo pipefail\nsource lib/errors.sh\nerrors::install\n",
			"lib/errors.sh": "errors::install() {\n  " + trap + "}\nerrors::helper() { make; }\n",
		}, ""},
		{"a library nobody sources", map[string]string{
			"lib/errors.sh": "errors::install() {\n  " + trap + "}\nerrors::helper() { make; }\n",
		}, "lib/errors.sh:2:errors::install"},
		{"errtrace in an unrelated script", map[string]string{
			"a.sh": "#!/bin/bash\n" + trap + "f() { make; }\nf\n",
			"b.sh": "#!/bin/bash\nset -E\n",
		}, "a.sh:2:(top level)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "err-trap-without-errtrace", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
}
