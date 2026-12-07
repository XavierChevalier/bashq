package signaltrapwithoutexit

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSignalTrapWithoutExit(t *testing.T) {
	const sh = "#!/bin/bash\n"
	checktest.Cases(t, "signal-trap-without-exit", "", []checktest.Case{
		// Reported: the handler runs, then the script goes on.
		{"a cleanup function on EXIT INT TERM", sh + "cleanup() {\n  rm -rf \"$work\"\n}\ntrap cleanup EXIT INT TERM\n", "5:(top level)"},
		{"a string that removes a file", sh + "trap 'rm -f \"$lock\"' INT\n", "2:(top level)"},
		{"TERM alone", sh + "trap 'rm -f \"$lock\"' TERM\n", "2:(top level)"},
		{"numbers, SIG prefix and lower case", sh + "trap 'rm -f x' 2\nwork\ntrap 'rm -f x' SIGTERM\nwork\ntrap 'rm -f x' sigint\n", "2:(top level) 4:(top level) 6:(top level)"},
		{"the classic 0 1 2 3 15", sh + "trap 'rm -f \"$tmp\"' 0 1 2 3 15\n", "2:(top level)"},
		{"double quotes expand the variables when the trap is set", sh + "trap \"rm -rf $work\" INT TERM\n", "2:(top level)"},
		{"the function calls one that cleans", sh + "stop_db() {\n  docker rm -f db\n}\ncleanup() {\n  stop_db\n}\ntrap cleanup INT\n", "8:(top level)"},
		{"functions that call each other do not loop", sh + "a() {\n  rm -f x\n  b\n}\nb() {\n  a\n}\ntrap a INT\n", "9:(top level)"},
		{"in a function", sh + "main() {\n  trap 'rm -f \"$lock\"' INT TERM\n  work\n}\n", "3:main"},
		{"set -e does not stop the script after the handler", sh + "set -euo pipefail\ntrap 'rm -f \"$lock\"' INT\n", "3:(top level)"},
		{"local variables are no flags", sh + "cleanup() {\n  local dir=$work f\n  f=$dir/lock\n  rm -f \"$f\"\n}\ntrap cleanup INT\n", "7:(top level)"},
		{"declare in a function is local", sh + "cleanup() {\n  declare dir=$work\n  rm -rf \"$dir\"\n}\ntrap cleanup INT\n", "6:(top level)"},
		{"a program by its path", sh + "trap './teardown.sh' INT\n", "2:(top level)"},
		{"through sudo", sh + "trap 'sudo umount /mnt/x' INT\n", "2:(top level)"},
		{"a known command in a file that sources a library", sh + "source lib.sh\ntrap 'rm -f \"$lock\"' INT\n", "3:(top level)"},
		{"exit in a subshell only leaves the subshell", sh + "trap 'rm -f x; (exit 1)' INT\n", "2:(top level)"},
		{"exec with redirections only does not replace the script", sh + "trap 'exec 2>&1; rm -f x' INT\n", "2:(top level)"},
		{"a reset at the end leaves the handler on during the work", sh + "trap 'rm -f \"$tmp\"' EXIT INT\nwork\ntrap - EXIT INT\n", "2:(top level)"},
		{"TERM still on when the next trap replaces INT only", sh + "trap cleanup_files EXIT INT TERM\ntrap 'exit 130' INT\ncleanup_files() {\n  rm -f x\n}\n", "2:(top level)"},
		// Not reported: the handler ends the script, may end it, or
		// cannot be read.
		{"exit in the string", sh + "trap 'rm -f x; exit 130' INT TERM\n", ""},
		{"exit with no status", sh + "trap 'rm -f x; exit' INT\n", ""},
		{"exit in the function", sh + "cleanup() {\n  rm -f x\n  exit 1\n}\ntrap cleanup INT\n", ""},
		{"a conditional exit", sh + "cleanup() {\n  rm -f x\n  if [[ $1 == INT ]]; then exit 130; fi\n}\ntrap 'cleanup INT' INT\n", ""},
		{"exit in a called function", sh + "die() {\n  exit 1\n}\ncleanup() {\n  rm -f x\n  die\n}\ntrap cleanup INT\n", ""},
		{"re-raised with kill", sh + "trap 'rm -f x; trap - INT; kill -INT $$' INT\ntrap 'rm -f x; trap - TERM; kill -s TERM \"$$\"' TERM\n", ""},
		{"exec replaces the script", sh + "trap 'rm -f x; exec true' INT\n", ""},
		{"the signal passed on to the child the script waits for", sh + "trap 'kill -TERM \"$child\"' TERM\nserver &\nchild=$!\nwait \"$child\"\n", ""},
		{"a flag the script reads", sh + "trap 'stop=1' INT TERM\nwhile (( !stop )); do\n  work\ndone\n", ""},
		{"a flag set in a function", sh + "on_term() {\n  rm -f x\n  running=false\n}\ntrap on_term TERM\n", ""},
		{"an arithmetic flag", sh + "trap 'rm -f x; ((stop++))' INT\n", ""},
		{"declare -g, export and printf -v set flags", sh + "a() {\n  rm -f x\n  declare -g stopped=1\n}\ntrap a INT\nwork\ntrap 'rm -f x; export STOP=1' INT\nwork\ntrap 'rm -f x; printf -v stop 1' INT\n", ""},
		{"return, break and continue", sh + "trap 'rm -f x; return 1' INT\ntrap 'rm -f x; break' TERM\n", ""},
		{"only prints a message", sh + "trap 'echo \"wait for the upgrade to end\" >&2' INT\ntrap : TERM\n", ""},
		{"a function not defined in the file", sh + "trap cleanup INT\n", ""},
		{"a variable as the handler", sh + "trap \"$on_int\" INT\ntrap \"$cleanup_cmd; rm -f x\" TERM\n", ""},
		{"a command substitution as the handler", sh + "trap \"$(handler_code)\" INT\n", ""},
		{"eval in the handler", sh + "trap 'rm -f x; eval \"$on_int\"' INT\n", ""},
		{"a function of another file may exit", sh + "trap 'rm -f x; die interrupted' INT\n", ""},
		{"a command bashq does not know may be such a function", sh + "cleanup() {\n  rm -f x\n  stop_all\n}\ntrap cleanup INT\n", ""},
		{"ignored on purpose", sh + "trap '' INT TERM\n", ""},
		{"reset", sh + "trap - INT TERM\ntrap INT\ntrap 2 15\ntrap -- - INT\n", ""},
		{"trap -p and -l", sh + "trap -p INT\ntrap -l\n", ""},
		{"EXIT alone", sh + "trap 'rm -f x' EXIT\n", ""},
		{"QUIT is ignored by bash anyway", sh + "trap 'rm -f x' QUIT\n", ""},
		{"HUP alone reloads on purpose", sh + "trap 'rm -f \"$cache\"' HUP\n", ""},
		{"a signal in a variable", sh + "trap 'rm -f x' \"$sig\"\n", ""},
		{"replaced by the traps right after it", sh + "trap 'rm -f x' EXIT INT TERM\ntrap 'exit 130' INT\ntrap 'exit 143' TERM\n", ""},
		{"in a subshell", sh + "( trap 'rm -f x' INT; work )\nout=$(trap 'rm -f x' INT; work)\n", ""},
		{"in the background or a pipeline", sh + "{ trap 'rm -f x' INT; work; } &\n{ trap 'rm -f x' INT; work; } | tee log\n", ""},
		{"a string that mentions trap", sh + "echo \"trap 'rm -f x' INT\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "signal-trap-without-exit", sh+"f() {\n  trap 'rm -f \"$lock\"' INT TERM\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != "the handler of INT does not exit: after Ctrl-C the script goes on; trap the cleanup on EXIT only, or end the handler with exit 130" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "signal-trap-without-exit", sh+"trap 'rm -f x' TERM HUP\n", "")
	if f := fs[0]; f.Message != "the handler of TERM does not exit: after kill the script goes on; trap the cleanup on EXIT only, or end the handler with exit 143" {
		t.Errorf("finding = %+v", f)
	}
}
