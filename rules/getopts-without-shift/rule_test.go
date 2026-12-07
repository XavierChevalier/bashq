package getoptswithoutshift

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestGetoptsWithoutShift(t *testing.T) {
	const loop = "while getopts 'vf:' opt; do\n  case $opt in\n    v) verbose=1 ;;\n    f) file=$OPTARG ;;\n  esac\ndone\n"
	checktest.Cases(t, "getopts-without-shift", "", []checktest.Case{
		// Reported: a read of the parameters after the loop.
		{"$1 after the loop", loop + "echo \"$1\"\n", "7:(top level)"},
		{"${1:-…} after the loop", loop + "src=${1:-.}\n", "7:(top level)"},
		{"$2 after the loop", loop + "dst=$2\n", "7:(top level)"},
		{"${10} after the loop", loop + "x=${10}\n", "7:(top level)"},
		{"$# counts the options", loop + "if [[ $# -eq 0 ]]; then exit 1; fi\n", "7:(top level)"},
		{"$@ holds the options", loop + "main \"$@\"\n", "7:(top level)"},
		{"$* holds the options", loop + "echo \"$*\"\n", "7:(top level)"},
		{"${@:2} counts from the first option", loop + "rest=(\"${@:2}\")\n", "7:(top level)"},
		{"for without in loops over $@", loop + "for f; do\n  echo \"$f\"\ndone\n", "7:(top level)"},
		{"for in $@", loop + "for f in \"$@\"; do :; done\n", "7:(top level)"},
		{"shift drops an option", loop + "shift\n", "7:(top level)"},
		{"shift 2 drops options", loop + "shift 2\n", "7:(top level)"},
		{"only the first read", loop + "a=$1\nb=$2\n", "7:(top level)"},
		{"a read in $( … )", loop + "name=$(basename \"$1\")\n", "7:(top level)"},
		{"a read in a heredoc", loop + "cat <<EOF\n$1\nEOF\n", "8:(top level)"},
		{"in a function", "f() {\n  local OPTIND opt\n  while getopts 'v' opt; do :; done\n  echo \"$1\"\n}\n", "4:f"},
		{"after the elif and else of the loop's if", "if [[ $mode == opts ]]; then\n  while getopts 'v' opt; do :; done\nelif [[ $mode == one ]]; then\n  echo \"$1\"\nelse\n  echo \"$2\"\nfi\necho \"$3\"\n", "8:(top level)"},
		{"after an if that holds the loop", "if true; then\n  while getopts 'v' opt; do :; done\nfi\necho \"$1\"\n", "4:(top level)"},
		{"getopts on \"$@\"", "while getopts 'v' opt \"$@\"; do :; done\necho \"$1\"\n", "2:(top level)"},
		{"a test that uses OPTIND does not cover the next command", loop + "[[ $# -ge $OPTIND ]] && echo \"$1\"\n", "7:(top level)"},
		{"set without new parameters", loop + "set -eo pipefail\necho \"$1\"\n", "8:(top level)"},
		{"set -o and its name", loop + "set -o pipefail\nset +o errexit\necho \"$1\"\n", "9:(top level)"},
		{"set -- reads $@", loop + "set -- \"$@\" extra\n", "7:(top level)"},
		{"a loop whose options do not all exit", "while getopts 'hv' opt; do\n  case $opt in\n    h) exit 0 ;;\n    v) verbose=1 ;;\n    *) exit 1 ;;\n  esac\ndone\necho \"$1\"\n", "8:(top level)"},
		{"every option exits but invalid ones go on", "while getopts 'h' opt; do\n  case $opt in\n    h) exit 0 ;;\n  esac\ndone\necho \"$1\"\n", "6:(top level)"},
		{"two loops, one finding per read", loop + "OPTIND=1\n" + loop + "echo \"$1\"\n", "14:(top level)"},
		{"each function its finding", "f() {\n  while getopts 'v' opt; do :; done\n  echo \"$1\"\n}\ng() {\n  while getopts 'v' opt; do :; done\n  echo \"$#\"\n}\n", "3:f 7:g"},

		// Not reported.
		{"shift $((OPTIND - 1))", loop + "shift $((OPTIND - 1))\necho \"$1\"\n", ""},
		{"shift \"$((OPTIND-1))\"", loop + "shift \"$((OPTIND-1))\"\necho \"$1\"\n", ""},
		{"shift $(( OPTIND - 1 ))", loop + "shift $(( OPTIND - 1 ))\necho \"$1\"\n", ""},
		{"shift $(($OPTIND - 1))", loop + "shift $(($OPTIND - 1))\necho \"$1\"\n", ""},
		{"shift `expr $OPTIND - 1`", loop + "shift `expr $OPTIND - 1`\necho \"$1\"\n", ""},
		{"a guarded shift", loop + "(( OPTIND > 1 )) && shift $((OPTIND - 1))\necho \"$1\"\n", ""},
		{"a shift in an if", loop + "if (( OPTIND > 1 )); then\n  shift $((OPTIND - 1))\nfi\necho \"$1\"\n", ""},
		{"a shift by a variable", loop + "n=$((OPTIND - 1))\nshift \"$n\"\necho \"$1\"\n", ""},
		{"set -- the operands", loop + "set -- \"${@:OPTIND}\"\necho \"$1\"\n", ""},
		{"eval of a set", loop + "eval \"set -- $opts\"\necho \"$1\"\n", ""},
		{"set -- an array", loop + "set -- \"${args[@]}\"\necho \"$1\"\n", ""},
		{"${@:OPTIND}", loop + "files=(\"${@:OPTIND}\")\n", ""},
		{"${@:$OPTIND}", loop + "files=(\"${@:$OPTIND}\")\n", ""},
		{"${!OPTIND}", loop + "file=${!OPTIND}\n", ""},
		{"$# against OPTIND in a test", loop + "if [ $# -lt \"$OPTIND\" ]; then exit 1; fi\n", ""},
		{"$# against OPTIND in arithmetic", loop + "count=$(( $# - OPTIND + 1 ))\n", ""},
		{"a C-style loop from OPTIND", loop + "for ((i = OPTIND; i <= $#; i++)); do echo \"${!i}\"; done\n", ""},
		{"the last argument", loop + "dst=${@: -1}\nlast=${!#}\n", ""},
		{"reads in the loop", "while getopts 'f:' opt; do\n  [[ -n $1 ]] || echo \"$0: bad -$opt $OPTARG\" >&2\ndone\nshift $((OPTIND - 1))\n", ""},
		{"$0 is not an operand", loop + "echo \"usage: $0 [-v] file\"\n", ""},
		{"no read after the loop", loop + "echo done\n", ""},
		{"reads before the loop", "echo \"$#\"\n" + loop, ""},
		{"a read in a function the scope declares", loop + "shift $((OPTIND - 1))\nf() {\n  echo \"$1\"\n}\n", ""},
		{"a read in another function", "f() {\n  while getopts 'v' opt; do :; done\n  shift $((OPTIND - 1))\n}\ng() {\n  echo \"$1\"\n}\n", ""},
		{"the top level does not see a function's loop", "parse() {\n  while getopts 'v' opt; do :; done\n}\nparse \"$@\"\nshift $((OPTIND - 1))\necho \"$1\"\n", ""},
		{"getopts on other arguments", "while getopts 'v' opt \"${args[@]}\"; do :; done\necho \"$1\"\n", ""},
		{"a getopts loop in a pipeline", "printf x | while getopts 'v' opt; do :; done\necho \"$1\"\n", ""},
		{"a read after the subshell of the loop", "(\n  while getopts 'v' opt; do :; done\n)\necho \"$1\"\n", ""},
		{"until getopts", "until ! getopts 'v' opt; do :; done\necho \"$1\"\n", ""},
		{"a read in the else of the loop's if", "if [[ $mode == opts ]]; then\n  while getopts 'v' opt; do :; done\nelse\n  echo \"$1\"\nfi\n", ""},
		{"a read in another item of the loop's case", "case $cmd in\n  run) while getopts 'v' opt; do :; done ;;\n  show) echo \"$1\" ;;\nesac\n", ""},
		{"a read in an outer loop's condition", "while (( $# > 0 )); do\n  while getopts 'v' opt; do :; done\n  shift $((OPTIND - 1))\n  OPTIND=1\n  files+=(\"$1\")\n  shift\ndone\n", ""},
		{"a loop that shifts in its body", "while getopts 'v' opt; do\n  shift $((OPTIND - 1))\n  OPTIND=1\ndone\necho \"$1\"\n", ""},
		{"every option exits", "usage() {\n  echo \"usage: x [-h] file\"\n  exit \"${1:-0}\"\n}\nwhile getopts ':h' opt; do\n  case $opt in\n    h) usage ;;\n    *) usage 1 >&2 ;;\n  esac\ndone\nmain \"$@\"\n", ""},
		{"shift 0", loop + "shift 0\n", ""},
		{"a getopts without loop", "getopts 'v' opt && verbose=1\necho \"$1\"\n", ""},
		{"the command line in a message", loop + "echo \"called with: $*\"\nlog \"args: $@\"\n", ""},
		{"the script run again with its arguments", loop + "[[ $EUID -eq 0 ]] || exec sudo \"$0\" \"$@\"\n", ""},
	})
	for _, tc := range []struct{ script, want string }{
		{loop + "select f; do :; done\n", "select f; do loops over $@ after getopts without shift $((OPTIND - 1)): it still holds the options; shift the options away after the loop"},
		{loop + "rest=(\"${@:2}\")\n", "${@:2} is read after getopts without shift $((OPTIND - 1)): it counts from the first option, not from the first operand; shift the options away after the loop"},
		{loop + "shift 2\n", "shift 2 runs after getopts without shift $((OPTIND - 1)): it drops options, not operands; shift the options away after the loop"},
	} {
		if fs, _ := checktest.Findings(t, "getopts-without-shift", tc.script, ""); len(fs) != 1 || fs[0].Message != tc.want {
			t.Errorf("findings = %+v, want %s", fs, tc.want)
		}
	}
	fs, _ := checktest.Findings(t, "getopts-without-shift", loop+"cp \"$1\" /tmp\n", "")
	want := "$1 is read after getopts without shift $((OPTIND - 1)): it is still the first option, not the first operand; shift the options away after the loop"
	if len(fs) != 1 || fs[0].Message != want || fs[0].Col != 5 || fs[0].Severity != "warning" {
		t.Errorf("findings = %+v, want one warning at column 5: %s", fs, want)
	}
}
