package arithmeticinjection

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestArithmeticInjection(t *testing.T) {
	checktest.Cases(t, "arithmetic-injection", "", []checktest.Case{
		// Reported: a value from outside reaches arithmetic unchecked.
		{"argument in (( ))", "f() {\n  (( $1 > 0 ))\n}\n", "2:f"},
		{"copy of an argument in $(( ))", "f() {\n  local n=\"$1\"\n  echo $(( n + 1 ))\n}\n", "3:f"},
		{"argument with a default", "f() {\n  local n=${1:-3}\n  sleep $(( n * 2 ))\n}\n", "3:f"},
		{"let", "f() {\n  let \"total = $1 + 1\"\n}\n", "2:f"},
		{"numeric operator of [[ ]]", "f() {\n  [[ $1 -gt 0 ]]\n}\n", "2:f"},
		{"[[ x -eq x ]] evaluates x", "f() {\n  [[ $1 -eq $1 ]] 2>/dev/null || return 1\n  (( $1 > 0 ))\n}\n", "2:f"},
		{"local -i", "f() {\n  local -i port=$1\n}\n", "2:f"},
		{"assignment to an integer variable", "declare -i total\ntotal=$1\n", "2:(top level)"},
		{"subscript of an indexed array", "f() {\n  local -a hosts=(a b)\n  echo \"${hosts[$1]}\"\n}\n", "3:f"},
		{"substring offset", "f() {\n  local s=abc\n  echo \"${s:$1:1}\"\n}\n", "3:f"},
		{"OPTARG in for (( ))", "while getopts 'n:' opt; do\n  case $opt in\n    n) count=$OPTARG ;;\n  esac\ndone\nfor ((i = 0; i < count; i++)); do :; done\n", "6:(top level)"},
		{"line read from the input", "while read -r size; do\n  (( total += size ))\ndone\n", "2:(top level)"},
		{"line read from a file", "read -r count < counter\necho $(( count + 1 ))\n", "2:(top level)"},
		{"here-string of an argument", "IFS=. read -r major _ <<< \"$1\"\n(( major > 1 ))\n", "2:(top level)"},
		{"for over the arguments", "for n in \"$@\"; do\n  (( sum += n ))\ndone\n", "2:(top level)"},
		{"function called with an argument of the script", "run() {\n  (( $1 > 0 ))\n}\nrun \"$1\"\n", "2:run"},
		{"main called with the script's arguments", "main() {\n  local workers=$1\n  (( workers > 0 )) || exit 1\n}\nmain \"$@\"\n", "3:main"},
		{"array of the arguments passed on", "run() {\n  (( $1 > 0 ))\n}\nargs=(\"$@\")\nrun \"${args[@]}\"\n", "2:run"},
		{"callback given an argument", "retry() { \"$@\"; }\nwait_for() {\n  (( $1 > 0 ))\n}\nretry wait_for \"$1\"\n", "3:wait_for"},
		{"function kept in a variable", "on_tick() {\n  (( $1 > 0 ))\n}\non_tick 1\nhandler=on_tick\n", "2:on_tick"},
		{"public function of a library", "lib::half() {\n  echo $(( $1 / 2 ))\n}\nlib::quarter() {\n  lib::half \"$(lib::half 8)\"\n}\n", "2:lib::half"},
		{"both arguments", "f() {\n  echo $(( $1 + $2 ))\n}\n", "2:f 2:f"},
		{"once per name", "f() {\n  (( $1 > 0 )) && echo $(( $1 * 2 ))\n}\n", "2:f"},
		{"check that does not leave", "f() {\n  [[ $1 =~ ^[0-9]+$ ]] || echo 'not a number' >&2\n  (( $1 > 0 ))\n}\n", "3:f"},
		{"validator whose failure is ignored", "is_int() { [[ $1 =~ ^[0-9]+$ ]]; }\nf() {\n  is_int \"$1\"\n  (( $1 > 0 ))\n}\n", "4:f"},
		{"regex not anchored at the end", "f() {\n  [[ $1 =~ ^[0-9]+ ]] || return 1\n  (( $1 > 0 ))\n}\n", "3:f"},
		{"regex that matches any character", "f() {\n  [[ $1 =~ ^.+$ ]] || return 1\n  (( $1 > 0 ))\n}\n", "3:f"},
		{"quoted regex matches literally", "f() {\n  [[ $1 =~ \"^[0-9]+$\" ]] || return 1\n  (( $1 > 0 ))\n}\n", "3:f"},
		{"check of another argument", "f() {\n  [[ $2 =~ ^[0-9]+$ ]] || return 1\n  (( $1 + $2 ))\n}\n", "3:f"},
		{"variable assigned again after its check", "f() {\n  local n=$1\n  [[ $n =~ ^[0-9]+$ ]] || return 1\n  n=$2\n  (( n > 0 ))\n}\n", "5:f"},
		{"argument after a shift", "f() {\n  [[ $1 =~ ^[0-9]+$ ]] || return 1\n  shift\n  (( $1 > 0 ))\n}\n", "4:f"},

		// Not reported.
		{"test builtin does not evaluate arithmetic", "f() {\n  [ \"$1\" -eq 1 ]\n  test \"$1\" -gt 0\n}\n", ""},
		{"string comparison in [[ ]]", "f() {\n  [[ $1 == 1 || $1 > 2 ]]\n}\n", ""},
		{"regex check that returns", "f() {\n  [[ $1 =~ ^[0-9]+$ ]] || return 1\n  (( $1 > 0 ))\n}\n", ""},
		{"signed regex check of a copy", "f() {\n  local n=${1:-0}\n  [[ $n =~ ^-?[0-9]+$ ]] || return 1\n  (( n > 0 ))\n}\n", ""},
		{"check of the argument a copy holds", "f() {\n  local n=$1\n  [[ $1 =~ ^[0-9]+$ ]] || return 1\n  (( n > 0 ))\n}\n", ""},
		{"regex with a bounded count", "f() {\n  [[ $1 =~ ^(0|[1-9][0-9]{0,4})$ ]] || return 1\n  (( $1 > 0 ))\n}\n", ""},
		{"regex in a variable", "re='^[0-9]+$'\nf() {\n  [[ $1 =~ $re ]] || return 1\n  (( $1 > 0 ))\n}\n", ""},
		{"if ! check then exit", "if ! [[ $1 =~ ^[0-9]+$ ]]; then\n  echo \"usage: $0 <minutes>\" >&2\n  exit 2\nfi\nsleep $(( $1 * 60 ))\n", ""},
		{"else branch that exits", "if [[ $1 =~ ^[0-9]+$ ]]; then\n  echo ok\nelse\n  exit 2\nfi\n(( $1 > 0 ))\n", ""},
		{"use in the branch of a check", "f() {\n  if [[ $1 =~ ^[0-9]+$ ]]; then\n    (( $1 > 0 ))\n  fi\n}\n", ""},
		{"use after && of a check", "f() {\n  [[ $1 =~ ^[0-9]+$ ]] && (( $1 > 0 ))\n}\n", ""},
		{"die after a check", "f() {\n  [[ $1 =~ ^[0-9]+$ ]] || die \"not a number: $1\"\n  (( $1 > 0 ))\n}\n", ""},
		{"block that returns", "f() {\n  [[ $1 =~ ^[0-9]+$ ]] || { echo bad >&2; return 1; }\n  (( $1 > 0 ))\n}\n", ""},
		{"function of the file that exits", "usage() {\n  echo \"usage: $0 <n>\" >&2\n  exit 2\n}\n[[ $1 =~ ^[0-9]+$ ]] || usage\n(( $1 > 0 ))\n", ""},
		{"check in a branch that exits", "if (( $# > 0 )); then\n  [[ $1 =~ ^[0-9]+$ ]] || exit 1\nfi\necho $(( ${1:-0} + 1 ))\n", ""},
		{"continue in a read loop", "while read -r n; do\n  [[ $n =~ ^[0-9]+$ ]] || continue\n  (( total += n ))\ndone < counts\n", ""},
		{"until the answer is a number", "until [[ $n =~ ^[0-9]+$ ]]; do\n  read -r -p 'count? ' n\ndone\n(( n > 0 ))\n", ""},
		{"case of a non-digit", "f() {\n  case $1 in\n    ''|*[!0-9]*) return 1 ;;\n  esac\n  (( $1 > 0 ))\n}\n", ""},
		{"case of numbers only", "f() {\n  case $1 in\n    +([0-9])) (( $1 > 0 )) ;;\n  esac\n}\n", ""},
		{"extglob check", "f() {\n  [[ $1 == +([0-9]) ]] || return 1\n  (( $1 > 0 ))\n}\n", ""},
		{"glob of a non-digit", "f() {\n  [[ $1 == *[!0-9]* ]] && return 1\n  (( $1 > 0 ))\n}\n", ""},
		{"printf -v with %d", "f() {\n  local n\n  printf -v n '%d' \"$1\" 2>/dev/null || return 1\n  (( n > 0 ))\n}\n", ""},
		{"[ x -eq x ] check", "f() {\n  [ \"$1\" -eq \"$1\" ] 2>/dev/null || return 1\n  (( $1 > 0 ))\n}\n", ""},
		{"validator that returns", "is_int() { [[ $1 =~ ^[0-9]+$ ]]; }\nf() {\n  is_int \"$1\" || return 1\n  (( $1 > 0 ))\n}\n", ""},
		{"validator of every argument", "calc::add() {\n  calc::_require_integers \"$@\" || return\n  echo $(($1 + $2))\n}\ncalc::_require_integers() {\n  local arg\n  for arg in \"$@\"; do\n    if [[ ! \"${arg}\" =~ ^-?[0-9]+$ ]]; then\n      return 2\n    fi\n  done\n}\n", ""},
		{"loop that checks every argument", "f() {\n  local arg\n  for arg in \"$@\"; do\n    [[ $arg =~ ^-?[0-9]+$ ]] || return 2\n  done\n  echo $(( $1 + $2 ))\n}\n", ""},
		{"errexit stops on a failed check", "#!/bin/bash\nset -e\n[[ $1 =~ ^[0-9]+$ ]]\n(( $1 > 0 ))\n", ""},
		{"values the script sets", "f() {\n  local i=0 n=${#items[@]}\n  (( i < n && $# > 0 && $? == 0 ))\n  echo $(( RANDOM % 6 ))\n}\n", ""},
		{"length and digits only", "f() {\n  (( ${#1} > 3 ))\n  echo $(( ${1//[!0-9]/} + 1 ))\n}\n", ""},
		{"function called with counters", "#!/bin/bash\nprogress() {\n  echo $(( $1 * 100 / $2 ))\n}\nfor ((i = 1; i <= 10; i++)); do progress \"$i\" 10; done\n", ""},
		{"retry called with a literal count", "#!/bin/bash\nretry() {\n  local tries=$1\n  shift\n  for ((i = 0; i < tries; i++)); do \"$@\" && return; done\n}\nretry 3 curl -fsS \"$1\"\n", ""},
		{"private helper given a status", "_record() {\n  local -r status=\"$1\"\n  (( status != 0 ))\n}\nrun() {\n  local status=0\n  false || status=$?\n  _record \"${status}\"\n}\n", ""},
		{"trap passes the status", "#!/bin/bash\ncleanup() {\n  (( $1 == 0 )) || echo failed\n}\ntrap 'cleanup $?' EXIT\n", ""},
		{"array of literals passed on", "#!/bin/bash\nrun() {\n  (( $1 > 0 ))\n}\nnums=(1 2 3)\nrun \"${nums[@]}\"\n", ""},
		{"associative array subscript", "declare -A seen\nf() {\n  seen[$1]=1\n  echo \"${seen[$1]}\"\n}\n", ""},
		{"array declared elsewhere", "f() {\n  hosts[$1]=up\n}\n", ""},
		{"read from the output of a command", "wc -l < f | while read -r n; do (( n > 1 )); done\nwhile read -r size _; do (( total += size )); done < <(du -s ./*)\n", ""},
		{"read of one character", "read -r -n 1 key\n(( key == 1 ))\n", ""},
		{"here-string of a command's output", "ver=$(uname -r)\nIFS=. read -r major _ <<< \"$ver\"\n(( major > 4 ))\n", ""},
		{"bashx test function", "test_should_add() {\n  (( $1 + $2 == $3 ))\n}\ntest::cases test_should_add <<'EOF'\n1 2 3\nEOF\n", ""},
		{"function given a table by test::cases", "sums_up() {\n  (( $1 + $2 == $3 ))\n}\ntest::cases sums_up <<'EOF'\n1 2 3\nEOF\n", ""},
		{"helper of a bashx test", "check_even() {\n  (( $1 % 2 == 0 ))\n}\ntest_should_be_even() {\n  check_even \"$1\"\n}\n", ""},
	})
	fs, _ := checktest.Findings(t, "arithmetic-injection", "f() {\n  local n=\"$1\"\n  echo $(( n + 1 ))\n}\n", "")
	if f := fs[0]; f.Col != 12 || f.Severity != "warning" ||
		f.Message != "$n is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ $n =~ ^[0-9]+$ ]] || return 1" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "arithmetic-injection", "x=${10}\nsleep $(( ${10} ))\n", "")
	if len(fs) != 1 || fs[0].Message != "${10} is evaluated as arithmetic without a check that it is a number: a value such as a[$(cmd)] runs cmd; check it first, [[ ${10} =~ ^[0-9]+$ ]] || exit 1" {
		t.Errorf("findings = %+v", fs)
	}
}

func TestArithmeticInjectionRegex(t *testing.T) {
	for re, want := range map[string]bool{
		`^[0-9]+$`:            true,
		`^-?[0-9]+$`:          true,
		`^[+-]?[0-9]+$`:       true,
		`^[[:digit:]]+$`:      true,
		`^[0-9]+(\.[0-9]+)?$`: true,
		`^(0|[1-9][0-9]*)$`:   true,
		`^[a-z_]+$`:           true, // no [, so no subscript
		`^$`:                  true,
		`^[0-9]+`:             false,
		`[0-9]+$`:             false,
		`^.+$`:                false,
		`^[^a-z]+$`:           false,
		`^[A-z]+$`:            false, // the range holds [
		`^[[:punct:]0-9]+$`:   false,
		`^[0-9]+$|^x`:         false,
		`^\[[0-9]+$`:          false,
		`^[0-9]+\$`:           false,
	} {
		if got := arithmeticInjectionRegexSafe(re); got != want {
			t.Errorf("arithmeticInjectionRegexSafe(%q) = %v, want %v", re, got, want)
		}
	}
}
