package exitstatuslost

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestExitStatusLost(t *testing.T) {
	checktest.Cases(t, "exit-status-lost", "", []checktest.Case{
		// A bare exit or return after a message on stderr.
		{"exit after a message in an or group", "build || { echo \"build failed\" >&2; exit; }\n", "1:(top level)"},
		{"die exits with no status", "die() { echo \"$*\" >&2; exit; }\n", "1:die"},
		{"die with a subshell body", "die() ( echo \"$*\" >&2; exit )\n", "1:die"},
		{"return after a message in a then", "f() {\n  if ! fetch; then\n    echo \"fetch failed\" >&2\n    return\n  fi\n}\n", "4:f"},
		{"1>&2 and /dev/stderr", "f() {\n  a || { echo x 1>&2; return; }\n  b || { printf 'x\\n' >/dev/stderr; return; }\n}\n", "2:f 3:f"},
		{"cat to stderr", "make || { cat \"$log\" >&2; exit; }\n", "1:(top level)"},
		{"a block redirected to stderr", "make || { echo \"make broke\"; exit; } >&2\n", "1:(top level)"},
		{"a function redirected to stderr", "die() {\n  echo \"$*\"\n  exit\n} >&2\n", "3:die"},
		{"usage redirected to stderr", "usage() { echo \"usage: x <host>\"; }\n[[ $# -eq 1 ]] || { usage >&2; exit; }\n", "2:(top level)"},
		{"a function that prints on stderr", "log_error() { echo \"ERROR: $*\" >&2; }\nf() {\n  fetch || { log_error \"fetch failed\"; return; }\n  parse\n}\n", "3:f"},
		{"message and then return", "f() {\n  if ! g; then echo \"g broke\" >&2 && return; fi\n}\n", "2:f"},
		{"a case branch", "case $1 in\n  start) run ;;\n  *) echo \"unknown command: $1\" >&2; exit ;;\nesac\n", "3:(top level)"},
		{"a command substitution", "x=$(compute || { echo \"compute failed\" >&2; exit; })\n", "1:(top level)"},
		{"a loop", "while read -r l; do\n  [[ $l ]] || { echo \"invalid empty line\" >&2; exit; }\ndone\n", "2:(top level)"},
		// A bare jump on a failure path, whatever the message says.
		{"after a failed command", "mkdir \"$d\" || { echo \"$d\" >&2; exit; }\nx=$(fetch) || { echo \"fetch broke\" >&2; exit; }\n", "1:(top level) 2:(top level)"},
		{"the else of an if on a command", "if make; then\n  ship\nelse\n  echo \"make broke\" >&2\n  exit\nfi\n", "5:(top level)"},
		{"the default branch of a case", "case $1 in\n  start) run ;;\n  *) echo \"$1?\" >&2; exit ;;\nesac\n", "3:(top level)"},
		{"a function named like die", "log::fatal() {\n  printf '%s\\n' \"$*\" >&2\n  exit\n}\n", "3:log::fatal"},
		// exit 0 or return 0 after an error message.
		{"exit 0 after an error message", "make || { echo \"error: make failed\" >&2; exit 0; }\n", "1:(top level)"},
		{"return 0 after an error message", "f() {\n  [[ -r $1 ]] || { echo \"cannot read $1\" >&2; return 0; }\n  cat \"$1\"\n}\n", "2:f"},
		{"the last return of a function", "f() {\n  work\n  echo \"work failed\" >&2\n  return\n}\n", "4:f"},
		{"the end of the file or a subshell", "( echo \"error: x\" >&2; exit )\ndeploy\necho \"deploy failed\" >&2\nexit\n", "1:(top level) 4:(top level)"},
		{"exit 0 at the end of the file", "deploy\necho \"deploy failed\" >&2\nexit 0\n", "3:(top level)"},
		{"exit 0 after an error logged by a function", "log_error() { echo \"ERROR: $*\" >&2; }\nmake || { log_error \"make broke\"; exit 0; }\n", "2:(top level)"},
		// Not reported.
		{"the status of the failed command", "make || exit\nf() {\n  make || return\n  next\n}\n", ""},
		{"exit with a status", "make || { echo \"failed\" >&2; exit 1; }\nmake || { echo \"failed\" >&2; exit $?; }\n", ""},
		{"after a command that is not a message", "make || { rm -f \"$tmp\"; exit; }\nmake || { diff -u a b >&2; exit; }\nmake || { report >&2; exit; }\n", ""},
		{"a message on standard output", "usage() { echo \"usage: x\"; }\n[[ $1 != -h ]] || { usage; exit; }\nmake || { echo \"failed\"; exit; }\n", ""},
		{"a message to a file or /dev/null", "make || { echo \"failed\" >>\"$log\"; exit; }\nmake || { echo \"failed\" >/dev/null; exit; }\nmake || { echo failed 2>/dev/null >&2; exit; }\n", ""},
		{"a message captured or piped", "make || { echo \"failed\" >&2 | tee x; exit; }\nx=$( { echo \"failed\"; exit; } )\n", ""},
		{"exit 0 after a message that is not an error", "make || { echo \"nothing to do\" >&2; exit 0; }\nmake || { echo \"no errors found\" >&2; exit 0; }\n", ""},
		{"exit 0 after an error that is skipped", "command -v shellcheck >/dev/null || { echo \"shellcheck not found, skipping\" >&2; exit 0; }\n", ""},
		{"a message that says it is not a failure", "git pull || { echo \"done, up to date\" >&2; exit; }\nflock -n 9 || { echo \"already running\" >&2; exit; }\nf() {\n  [[ -d $1 ]] || { echo \"warning: $1 failed to mount\" >&2; return; }\n  rm -r \"$1\"\n}\n", ""},
		{"a message after a test, with no error word", "if ! [ -f \"$f\" ]; then\n  printf 'there is no %s to migrate\\n' \"$f\" >&2\n  exit\nfi\n[[ $lock ]] && { echo \"another run holds the lock\" >&2; exit; }\nf() {\n  if [ -z \"$dir\" ]; then\n    echo \"empty dir, leaving\" >&2\n    return\n  fi\n  work\n}\n", ""},
		{"a message with no error word, not on a failure path", "if [[ $1 == x ]]; then\n  echo \"$1\" >&2\n  exit\nfi\n", ""},
		{"a function that ends with its own exit", "usage() {\n  echo \"usage: x\" >&2\n  exit 2\n}\n[[ $# -eq 1 ]] || { usage >&2; exit; }\n", ""},
		{"a trap handler", "on_exit() {\n  echo \"cleanup after a failure\" >&2\n  exit\n}\ntrap on_exit EXIT\non_int() {\n  echo \"interrupted, aborting\" >&2\n  exit\n}\ntrap -- 'on_int' INT TERM\n", ""},
		{"a help branch of a case", "usage() { echo \"usage: x\"; }\ncase $1 in\n  -h|--help) usage >&2; exit ;;\nesac\n", ""},
		{"a test for -h or --help", "usage() { echo \"usage: x\"; }\nif [[ $1 == -h ]]; then\n  usage >&2\n  exit\nfi\n[[ $1 != --help ]] || { usage >&2; exit; }\n", ""},
		{"the else of a test for -h", "usage() { echo \"usage: x\"; }\nif [[ $1 == -h ]]; then\n  usage\n  exit\nelse\n  usage >&2\n  exit\nfi\n", "7:(top level)"},
		{"printf -v prints nothing", "make || { printf -v msg 'failed %s' x >&2; exit; }\n", ""},
		{"exec replaces the shell", "make || { exec cat log >&2; exit; }\n", ""},
	})
	fs, _ := checktest.Findings(t, "exit-status-lost", "die() {\n  echo \"$*\" >&2\n  exit\n}\n", "")
	if f := fs[0]; f.Line != 3 || f.Col != 3 || f.Severity != "error" ||
		f.Message != "exit after an error message exits with the message's status, 0: the failure reports success; exit 1" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "exit-status-lost", "f() {\n  g || { echo \"g failed\" >&2; return 0; }\n}\n", "")
	if f := fs[0]; f.Col != 31 || f.Message != "return 0 after an error message: the failure reports success; return 1" {
		t.Errorf("finding = %+v", f)
	}
}
