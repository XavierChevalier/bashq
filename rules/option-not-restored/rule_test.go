package optionnotrestored

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestOptionNotRestored(t *testing.T) {
	checktest.Cases(t, "option-not-restored", "", []checktest.Case{
		// Options turned off that keep the script safe.
		{"set +e left off", "f() {\n  set +e\n  rm -r \"$1\"\n}\n", "2:f"},
		{"every strict-mode option turned off", "f() {\n  set +o errexit\n  set +u\n  set +o pipefail\n  set +E\n  shopt -u inherit_errexit\n  x\n}\n", "2:f 3:f 4:f 5:f 6:f"},
		{"one finding per command", "f() {\n  set +euo pipefail\n  x\n}\n", "2:f"},
		{"partly undone", "f() {\n  set +eu\n  x\n  set -e\n}\n", "2:f"},
		// Options turned on that change later code.
		{"set -x left on", "f() {\n  set -x\n  deploy\n}\n", "2:f"},
		{"set options that change later commands", "f() {\n  set -f\n  set -o noglob\n  set -C\n  set -a\n  set -v\n  set -o posix\n  x\n}\n", "2:f 3:f 4:f 5:f 6:f 7:f"},
		{"shopt options that change globs and tests", "f() {\n  shopt -s nullglob failglob\n  shopt -s dotglob globstar nocaseglob\n  shopt -s nocasematch lastpipe expand_aliases\n  x\n}\n", "2:f 3:f 4:f"},
		{"shopt -s -o names a set option", "f() {\n  shopt -s -o xtrace\n  x\n}\n", "2:f"},
		{"a test after the change uses it", "is_yes() {\n  shopt -s nocasematch\n  [[ $1 == y || $1 == yes ]]\n}\n", "2:is_yes"},
		{"an if after the change uses it", "is_yes() {\n  shopt -s nocasematch\n  if [[ $1 == y ]]; then return 0; fi\n  return 1\n}\n", "2:is_yes"},
		{"in a loop", "f() {\n  for d in a b; do\n    set +e\n    make -C \"$d\"\n  done\n}\n", "3:f"},
		// Not reported: the strict mode, the defaults, extglob.
		{"strict mode turned on", "f() {\n  set -euo pipefail\n  set -o errexit\n  x\n}\n", ""},
		{"back to the default", "f() {\n  set +x\n  set +f\n  shopt -u nullglob\n  x\n}\n", ""},
		{"extglob only makes more patterns valid", "f() {\n  shopt -s extglob\n  echo \"${1##+([[:space:]])}\"\n}\n", ""},
		{"set -- sets the arguments", "f() {\n  set -- a b\n  set -e -- \"$@\"\n  x\n}\n", ""},
		{"set -o alone prints", "f() {\n  set +o\n  set -o\n  shopt -p nullglob\n  shopt -q nullglob\n  x\n}\n", ""},
		// Undone later in the function.
		{"undone by the opposite flag", "f() {\n  set +e\n  x\n  set -e\n}\n", ""},
		{"undone in another spelling", "f() {\n  set +o pipefail\n  x\n  set -eo pipefail\n}\n", ""},
		{"shopt -u after shopt -s", "f() {\n  shopt -s nullglob dotglob\n  x=(*)\n  shopt -u nullglob dotglob\n}\n", ""},
		{"undone under a condition", "f() {\n  [[ $- == *e* ]] && had_e=1\n  set +e\n  x\n  [[ -n $had_e ]] && set -e\n}\n", ""},
		{"eval of the saved state", "f() {\n  local saved\n  saved=$(set +o)\n  set +e\n  x\n  eval \"$saved\"\n}\n", ""},
		{"set -$saved_flags", "f() {\n  local flags=$-\n  set +eu\n  x\n  set -$flags\n}\n", ""},
		{"$restore holding shopt -p", "f() {\n  local restore\n  restore=$(shopt -p nullglob)\n  shopt -s nullglob\n  x=(*)\n  $restore\n}\n", ""},
		{"shopt with a saved flag", "f() {\n  shopt -s nullglob\n  x=(*)\n  shopt \"$flag\" nullglob\n}\n", ""},
		{"trap RETURN undoes it", "f() {\n  trap 'set -e' RETURN\n  set +e\n  x\n}\n", ""},
		{"trap RETURN of the saved state", "f() {\n  trap \"$(shopt -p nullglob)\" RETURN\n  shopt -s nullglob\n  x=(*)\n}\n", ""},
		{"a function of the file undoes it", "strict() { set -euo pipefail; }\nf() {\n  set +e\n  x\n  strict\n}\n", ""},
		{"local - before set", "f() {\n  local -\n  set +e -x\n  x\n}\n", ""},
		// Not undone.
		{"undone before is not undone", "f() {\n  set +e\n  x\n  set -e\n  set +e\n  y\n}\nset -e\n", "5:f"},
		{"set +x hides a secret, set -x gives the trace back", "f() {\n  set +x\n  login \"$TOKEN\"\n  set -x\n  deploy\n}\n", ""},
		{"a temporary set -e in a lenient file", "f() {\n  set -e\n  make\n  set +e\n  x\n}\n", ""},
		{"set +e after set -e in a strict script", "set -e\nf() {\n  set -e\n  make\n  set +e\n  x\n}\n", "5:f"},
		{"undone in a subshell", "f() {\n  set +e\n  ( set -e; x )\n  y\n}\n", "2:f"},
		{"undone in a nested function", "f() {\n  set +e\n  x\n  g() { set -e; }\n}\n", "2:f"},
		{"local - after the change", "f() {\n  set +e\n  local -\n  x\n}\n", "2:f"},
		{"local - does not restore shopt", "f() {\n  local -\n  shopt -s nullglob\n  x=(*)\n}\n", "3:f"},
		{"trap on EXIT is not on return", "f() {\n  trap 'set -e' EXIT\n  set +e\n  x\n}\n", "3:f"},
		// Code that does not leak.
		{"top level", "set +e\nshopt -s nullglob\nx\n", ""},
		{"in a subshell", "f() {\n  ( set +e; x )\n  y=$(set +e; x)\n}\n", ""},
		{"function body in a subshell", "f() (\n  set +e\n  x\n)\n", ""},
		{"called only in subshells", "list() {\n  shopt -s nullglob\n  printf '%s\\n' *.log\n}\nlogs=$(list)\nlist | wc -l\n( list )\n", ""},
		{"called in a subshell and directly", "list() {\n  shopt -s nullglob\n  printf '%s\\n' *.log\n}\nlogs=$(list)\nlist\n", "2:list"},
		{"a trap handler", "cleanup() {\n  set +e\n  rm -rf \"$tmp\"\n}\ntrap cleanup EXIT\nstop() {\n  set +e\n  kill \"$pid\"\n}\ntrap -- 'stop; exit 130' INT\n", ""},
		{"a function that ends with exit", "finish() {\n  set +e\n  docker compose down\n  exit \"$1\"\n}\nstart() {\n  shopt -s nullglob\n  exec server *.conf\n}\n", ""},
		{"exit at the end, return before", "finish() {\n  set +e\n  [[ -n $1 ]] || return 1\n  docker compose down\n  exit \"$1\"\n}\n", "2:finish"},
		// Changes made on purpose for the whole script.
		{"main", "main() {\n  set +e\n  x\n}\nrun_main() {\n  set -x\n  x\n}\napp::main() {\n  shopt -s nullglob\n  x\n}\n", ""},
		{"the last thing the function does", "debug_on() {\n  set -x\n}\nlenient() {\n  echo lenient\n  set +e\n  return 0\n}\n", ""},
		{"a switch of several options", "f() {\n  [[ ${DEBUG:-} ]] && set -x\n  if [[ ${VERBOSE:-} ]]; then\n    set -v\n  fi\n  export PS4='+ ${LINENO}: '\n}\n", ""},
		{"a trace switch before work", "f() {\n  [[ ${DEBUG:-} ]] && set -x\n  deploy\n}\n", ""},
		{"an option of the command line", "parse() {\n  while (($#)); do\n    case $1 in\n      -x | --trace) set -x ;;\n      -k) set +e ;;\n    esac\n    shift\n  done\n}\n", ""},
		{"getopts", "parse() {\n  while getopts 'xk' opt; do\n    case $opt in\n      x) set -x ;;\n      k) shopt -s nullglob ;;\n    esac\n  done\n}\n", ""},
		{"a set-up function turns options on", "init() {\n  shopt -s nullglob\n  readonly ROOT=$PWD\n  load\n}\nconfigure() {\n  set -euo pipefail\n  shopt -s globstar\n  load\n}\n", ""},
		{"a set-up function still turns errexit off", "app_setup() {\n  set +u\n  source venv/bin/activate\n}\n", "2:app_setup"},
		// Changes that change nothing.
		{"already on at the top level", "shopt -s nullglob\nf() {\n  shopt -s nullglob\n  x=(*)\n}\n", ""},
		{"errexit never on in the script", "#!/bin/bash\nf() {\n  set +e\n  x\n}\nf\n", ""},
		{"errexit on in the shebang", "#!/bin/bash -e\nf() {\n  set +e\n  x\n}\nf\n", "3:f"},
		{"errexit on in another function", "#!/bin/bash\nmain() {\n  set -e\n  f\n}\nf() {\n  set +e\n  x\n}\nmain\n", "7:f"},
		{"a sourced file may turn it on", "#!/bin/bash\nsource lib.sh\nf() {\n  set +e\n  x\n}\nf\n", "4:f"},
	})
	fs, _ := checktest.Findings(t, "option-not-restored", "f() {\n  set +e -x\n  rm -r \"$1\"\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != "set +e -x in f is not undone: errexit stays off, xtrace stays on for the callers and the rest of the script; add local - before it, restore it before returning, or use a subshell" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "option-not-restored", "f() {\n  shopt -s nullglob dotglob\n  x=(*)\n}\n", "")
	if f := fs[0]; f.Message != "shopt -s nullglob dotglob in f is not undone: nullglob and dotglob stay on for the callers and the rest of the script; restore it before returning, or use a subshell" {
		t.Errorf("finding = %+v", f)
	}
}

// bashx runs each test_* function of a *.test.sh file, and its hooks, in
// a subshell of their own.
func TestOptionNotRestoredBashx(t *testing.T) {
	test := "source bashx.sh\nbefore_each() {\n  shopt -s nullglob\n  cd \"$(test::tmp_dir)\"\n}\ntest_should_list() {\n  set +e\n  x\n  assert \"$?\" == 1\n}\n"
	_, got := checktest.ProjectFindings(t, "option-not-restored", map[string]string{"calc.test.sh": test, "calc.sh": test}, "")
	if got != "calc.sh:7:test_should_list" {
		t.Errorf("findings = %q", got)
	}
}
