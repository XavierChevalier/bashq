package shortcircuitatend

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestShortCircuitAtEnd(t *testing.T) {
	checktest.Cases(t, "short-circuit-at-end", "", []checktest.Case{
		// Reported: the function returns 1 when the test is false.
		{"test && echo", "log_debug() {\n  [[ ${DEBUG:-} == 1 ]] && echo \"debug: $*\" >&2\n}\n", "2:log_debug"},
		{"test && rm", "cleanup() {\n  [[ -d $tmp ]] && rm -rf \"$tmp\"\n}\n", "2:cleanup"},
		{"[ ] and test", "f() {\n  [ -f x ] && source x\n}\ng() {\n  test -n \"$1\" && shift\n}\n", "2:f 5:g"},
		{"arithmetic test", "f() {\n  (( verbose )) && echo done\n}\n", "2:f"},
		{"negated command", "f() {\n  ! grep -q x f && echo x >>f\n}\n", "2:f"},
		{"test && a && b", "f() {\n  [[ -n $d ]] && cd \"$d\" && make\n}\n", "2:f"},
		{"assignment", "f() {\n  [[ -z $x ]] && x=default\n}\ng() {\n  [[ $x ]] && (( n += 1 ))\n}\n", "2:f 5:g"},
		{"exit or die when the test holds", "f() {\n  [[ $# -eq 0 ]] && die \"no argument\"\n}\ng() {\n  [[ $1 == -h ]] && { usage; exit 0; }\n}\n", "2:f 5:g"},
		{"command -v guard", "f() {\n  command -v jq >/dev/null && jq . f.json\n}\n", "2:f"},
		{"predicate as guard", "f() {\n  is_ci && echo \"::group::\"\n}\n", "2:f"},
		{"kill acts, kill -0 asks", "f() {\n  [[ -n $pid ]] && kill \"$pid\"\n}\ng() {\n  [[ -n $pid ]] && kill -0 \"$pid\"\n}\n", "2:f"},
		{"in a { } group", "f() {\n  echo a\n  {\n    [[ $x ]] && echo b\n  }\n}\n", "4:f"},
		{"subshell body", "f() (\n  [[ $x ]] && echo b\n)\n", "2:f"},
		{"last command of an if branch", "f() {\n  if [[ $a ]]; then\n    [[ $b ]] && echo b\n  else\n    echo c\n  fi\n}\n", "3:f"},
		{"last command of a case branch", "f() {\n  case $1 in\n    a) [[ $x ]] && echo a ;;\n    *) echo b ;;\n  esac\n}\n", "3:f"},
		{"nested function", "outer() {\n  inner() {\n    [[ $x ]] && echo x\n  }\n  inner\n}\n", "3:inner"},
		{"function followed by &&", "f() {\n  [[ $x ]] && echo a\n} && g\n", "2:f"},
		{"end of a script", "#!/bin/bash\nmain() { echo hi; }\n[[ \"${BASH_SOURCE[0]}\" == \"$0\" ]] && main \"$@\"\n", "3:(top level)"},
		{"end of a library", "f() { :; }\n[[ -z ${X:-} ]] && X=1\n", "2:(top level)"},
		{"check that dies", "check_root() {\n  [[ $EUID -ne 0 ]] && die \"run as root\"\n}\n", "2:check_root"},
		{"lookup that assigns or logs", "get_font() {\n  [[ -z $font ]] && font=mono\n}\nfind_x() {\n  [[ $v ]] && echo found >&2\n}\n", "2:get_font 5:find_x"},

		// Not reported.
		{"ends with ||", "f() {\n  [[ $x ]] && echo a || echo b\n}\ng() {\n  [[ $x ]] && echo a || true\n}\n", ""},
		{"an if", "f() {\n  if [[ $x ]]; then echo a; fi\n}\n", ""},
		{"return after the list", "f() {\n  [[ $x ]] && echo a\n  return 0\n}\n", ""},
		{"in the middle of a body", "f() {\n  [[ $x ]] && echo a\n  echo b\n}\n", ""},
		{"only tests", "f() {\n  [[ -n $x ]] && [[ -f $x ]]\n}\n", ""},
		{"ends with a query", "f() {\n  [[ -f $f ]] && grep -q x \"$f\"\n}\ng() {\n  [[ -n $1 ]] && command -v \"$1\" >/dev/null\n}\nh() {\n  [[ -d $1 ]] && git -C \"$1\" rev-parse --git-dir >/dev/null\n}\n", ""},
		{"ends with return", "f() {\n  [[ $x ]] && return 0\n}\ng() {\n  [[ $x ]] && { echo a; return 1; }\n}\n", ""},
		{"starts with an action", "f() {\n  cd \"$d\" && [[ -f Makefile ]] && make\n}\n", ""},
		{"predicate", "is_ready() {\n  [[ -f $pidfile ]] && curl -fs localhost >/dev/null\n}\nhasKey() {\n  [[ -n $1 ]] && jq -e \".$1\" f >/dev/null\n}\nfile_exists() {\n  [[ -n $1 ]] && stat \"$1\" >/dev/null\n}\nready() {\n  [[ -S $sock ]] && curl -fs --unix-socket \"$sock\" x\n}\nfunc_lalib_p() {\n  test -f \"$1\" && sed 4q \"$1\" | func_generated_p\n}\n", ""},
		{"a p alone is no predicate", "p() {\n  [[ $x ]] && echo x\n}\n", "2:p"},
		{"test functions", "test_should_print() {\n  [[ -f out ]] && cat out\n}\ntestPrint() {\n  [[ $a ]] && echo a\n}\n", ""},
		{"check whose test is the good case", "check_port() {\n  [[ -n $1 ]] && curl -fs \"localhost:$1\" >/dev/null\n}\n", ""},
		{"prints what it tested", "branch_prompt() {\n  [[ -n $branch ]] && echo \"($branch)\"\n}\nstatus() {\n  (( code != 0 )) && printf '%s' \"$code\"\n}\n", ""},
		{"lookup that prints", "find_config() {\n  [[ -f ~/.cfg ]] && echo ~/.cfg\n}\n", ""},
		{"completion function", "_foo() {\n  [[ $cur == -* ]] && COMPREPLY=($(compgen -W '-a -b' -- \"$cur\"))\n}\n_bar() {\n  [[ $x ]] && echo a\n}\ncomplete -F _bar bar\n", ""},
		{"background", "f() {\n  [[ $x ]] && sync_files &\n}\n", ""},
		{"loop body", "f() {\n  for x in a b; do\n    [[ $x == a ]] && echo a\n  done\n}\n", ""},
		{"command from an expansion", "f() {\n  [[ $x ]] && \"$@\"\n}\n", ""},
		{"script that ends with an if", "[[ $x ]] && echo a\nif [[ $y ]]; then echo b; fi\n", ""},
		{"script that ends with a function", "[[ $x ]] && echo a\nf() {\n  :\n}\n", ""},
	})
	fs, _ := checktest.Findings(t, "short-circuit-at-end", "log_debug() {\n  [[ ${DEBUG:-} == 1 ]] && echo \"debug: $*\" >&2\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != "the function ends with a test && command: it returns 1 when the test is false, which stops a set -e caller; use if … then … fi, or add return 0" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "short-circuit-at-end", "#!/bin/bash\n[[ $x ]] && echo x\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "the script ends with a test && command: it exits 1 when the test is false, and a source of it returns 1, which stops a set -e caller; use if … then … fi" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "short-circuit-at-end", "f() { :; }\n[[ $x ]] && X=1\n", "")
	if f := fs[0]; f.Message != "the library ends with a test && command: source returns 1 when the test is false, which stops a set -e script that sources it; use if … then … fi" {
		t.Errorf("finding = %+v", f)
	}
}
