package readonlyinfunction

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestReadonlyInFunction(t *testing.T) {
	checktest.Cases(t, "readonly-in-function", "", []checktest.Case{
		{"readonly with a value", "f() {\n  readonly X=1\n}\n", "2:f"},
		{"declare -gr", "f() {\n  declare -gr X=1\n}\n", "2:f"},
		{"typeset -gr", "f() {\n  typeset -gr X=1\n}\n", "2:f"},
		{"local -g is global too", "f() {\n  local -gr X=1\n}\n", "2:f"},
		{"-g and -r apart, in any order", "f() {\n  declare -r -g X=1\n}\n", "2:f"},
		{"readonly arrays", "f() {\n  readonly -a A=(1 2)\n  readonly -A M=([k]=1)\n}\n", "2:f 3:f"},
		{"declare -gra", "f() {\n  declare -gra A=(1 2)\n}\n", "2:f"},
		{"empty value", "f() {\n  readonly X=\n}\n", "2:f"},
		{"append", "f() {\n  readonly X+=a\n}\n", "2:f"},
		{"each name of the command", "f() {\n  readonly A=1 B=2 C\n}\n", "2:f 2:f"},
		{"value from an argument", "f() {\n  readonly MODE=\"$1\"\n}\n", "2:f"},
		{"in a branch", "f() {\n  if [[ $1 == -v ]]; then\n    readonly VERBOSE=1\n  fi\n}\n", "3:f"},
		{"case on another name", "f() {\n  case $1 in\n    -v) readonly VERBOSE=1 ;;\n  esac\n}\n", "3:f"},
		{"main called once", "main() {\n  readonly LOG=/var/log/app.log\n}\nmain \"$@\"\n", "2:main"},
		{"nested function", "f() {\n  g() {\n    readonly X=1\n  }\n}\n", "3:g"},
		{"function keyword", "function f {\n  readonly X=1\n}\n", "2:f"},
		{"local after the readonly is too late", "f() {\n  readonly X=1\n  local X\n}\n", "2:f"},
		{"local -g is no local", "f() {\n  local -g X\n  readonly X=1\n}\n", "3:f"},
		{"declare -gr ignores a local of the same name", "f() {\n  local X\n  declare -gr X=1\n}\n", "3:f"},
		{"test on another name", "f() {\n  [[ -f $1 ]] || return 1\n  readonly CONF=\"$1\"\n}\n", "3:f"},
		{"test after the readonly", "f() {\n  readonly X=\"$1\"\n  [[ -n $X ]] || return 1\n}\n", "2:f"},
		{"guard on one name does not guard the next", "f() {\n  [[ -v A ]] || readonly A=1\n  readonly B=2\n}\n", "3:f"},
		{"run-once test on a local", "f() {\n  local done=$1\n  [[ -n $done ]] && return 0\n  readonly X=1\n}\n", "4:f"},
		{"run-once test with no return", "f() {\n  [[ -n ${loaded:-} ]] || loaded=1\n  readonly X=1\n}\n", "3:f"},
		{"function body in braces in a subshell", "( f() {\n  readonly X=1\n} )\n", "2:f"},

		{"local -r", "f() {\n  local -r X=1\n}\n", ""},
		{"declare -r without -g is local", "f() {\n  declare -r X=1\n  declare -xr Y=2\n}\n", ""},
		{"typeset -r without -g is local", "f() {\n  typeset -r X=1\n}\n", ""},
		{"readonly without a value", "f() {\n  X=1\n  readonly X\n}\n", ""},
		{"declare -gr without a value", "f() {\n  declare -gr X\n}\n", ""},
		{"readonly -f", "f() {\n  readonly -f g\n}\n", ""},
		{"readonly -p", "f() {\n  readonly -p\n}\n", ""},
		{"export is no constant", "f() {\n  export X=1\n  declare -gx Y=2\n}\n", ""},
		{"readonly on a local of the function", "f() {\n  local X\n  readonly X=1\n}\n", ""},
		{"include guard -v", "f() {\n  [[ -v X ]] || readonly X=1\n}\n", ""},
		{"include guard -z in an if", "f() {\n  if [[ -z ${X:-} ]]; then\n    readonly X=1\n  fi\n}\n", ""},
		{"include guard +x", "f() {\n  [[ -n ${X+x} ]] || readonly X=1\n}\n", ""},
		{"include guard with [ ]", "f() {\n  [ -z \"${X:-}\" ] && readonly X=1\n}\n", ""},
		{"include guard with declare -p", "f() {\n  declare -p X >/dev/null 2>&1 || declare -gr X=1\n}\n", ""},
		{"include guard with a case", "f() {\n  case ${X:-} in\n    '') readonly X=1 ;;\n  esac\n}\n", ""},
		{"include guard by an early return", "f() {\n  [[ -v X ]] && return 0\n  readonly X=1\n}\n", ""},
		{"run-once guard by an early return", "f() {\n  [[ -n ${loaded:-} ]] && return 0\n  loaded=1\n  readonly X=1 Y=2\n}\n", ""},
		{"run-once guard around it", "f() {\n  if (( ! loaded )); then\n    loaded=1\n    readonly X=1\n  fi\n}\n", ""},
		{"run-once guard on a constant", "f() {\n  if [[ -v LOADED ]]; then\n    return\n  fi\n  readonly LOADED=1 X=2\n}\n", ""},
		{"subshell", "f() {\n  ( readonly X=1; g )\n}\n", ""},
		{"command substitution", "f() {\n  out=$(readonly X=1; g)\n}\n", ""},
		{"function body is a subshell", "f() (\n  readonly X=1\n)\n", ""},
		{"pipeline", "f() {\n  g | readonly X=1\n}\n", ""},
		{"background", "f() {\n  { readonly X=1; g; } &\n  wait\n}\n", ""},
		{"top level", "readonly X=1\ndeclare -gr Y=2\nif true; then\n  readonly Z=3\nfi\n", ""},
	})
	fs, _ := checktest.Findings(t, "readonly-in-function", "f() {\n  readonly X=1\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != `readonly in a function makes X a global constant: the second call fails with "readonly variable"; use local -r, or move it to the top level` {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "readonly-in-function", "f() {\n  declare -g -r X=1\n}\n", "")
	if f := fs[0]; f.Col != 3 || !strings.HasPrefix(f.Message, "declare -g -r in a function makes X a global constant: ") {
		t.Errorf("finding = %+v", f)
	}
}

// TestReadonlyInFunctionBashx: bashx runs each case of a test file in a
// subshell of its own, and before_all once: their constants never fail.
func TestReadonlyInFunctionBashx(t *testing.T) {
	_, got := checktest.ProjectFindings(t, "readonly-in-function", map[string]string{
		"calc.test.sh": "#!/usr/bin/env bash\n" +
			"before_all() {\n  readonly FIXTURES=/tmp/f\n}\n" +
			"before_each() {\n  readonly WORK=/tmp/w\n}\n" +
			"after_each() {\n  readonly DONE=1\n}\n" +
			"test_should_add() {\n  readonly EXPECTED=5\n}\n" +
			"helper() {\n  readonly SEEN=1\n}\n",
		"calc.sh": "test_mode() {\n  readonly MODE=test\n}\n",
	}, "")
	if want := "calc.sh:2:test_mode calc.test.sh:15:helper"; got != want {
		t.Errorf("findings = %q, want %q", got, want)
	}
}
