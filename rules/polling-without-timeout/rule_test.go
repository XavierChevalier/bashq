package pollingwithouttimeout

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestPollingWithoutTimeout(t *testing.T) {
	checktest.Cases(t, "polling-without-timeout", "", []checktest.Case{
		// What a loop waits for.
		{"until a command", "until curl -fsS --max-time 2 \"$url/health\"; do sleep 2; done\n", "1:(top level)"},
		{"while not a command", "while ! pg_isready -h db; do\n  sleep 1\ndone\n", "1:(top level)"},
		{"until a file test", "until [[ -f /run/app/ready ]]; do sleep 1; done\n", "1:(top level)"},
		{"a file test with [ ]", "while [ ! -S \"$sock\" ]; do sleep 1; done\n", "1:(top level)"},
		{"a pipeline reads its first command", "until kubectl get pods -l app=web | grep -q Running; do sleep 5; done\n", "1:(top level)"},
		{"a list of polls", "until [[ -e /dev/xvdf ]] && nc -z db 5432; do sleep 1; done\n", "1:(top level)"},
		{"a command substitution in a test", "until [[ \"$(docker inspect -f '{{.State.Health.Status}}' db)\" == healthy ]]; do sleep 1; done\n", "1:(top level)"},
		{"a function of the file that polls", "ready() { curl -fs \"$url\" >/dev/null; }\nuntil ready; do sleep 1; done\n", "2:(top level)"},
		{"a command the script cannot name", "retry() {\n  until \"$@\"; do sleep 1; done\n}\n", "2:retry"},
		{"a timeout per try is not a bound", "until timeout 5 curl -fs x; do sleep 1; done\n", "1:(top level)"},
		{"a pid read from a file", "while kill -0 \"$(cat app.pid)\" 2>/dev/null; do sleep 1; done\n", "1:(top level)"},
		{"in a function", "wait_db() {\n  until nc -z db 5432; do\n    sleep 1\n  done\n}\n", "2:wait_db"},
		{"a port opened with /dev/tcp", "until (echo >\"/dev/tcp/$host/$port\") 2>/dev/null; do sleep 1; done\n", "1:(top level)"},
		{"an assignment has the status of its substitution", "until out=$(curl -fs \"$url\"); do sleep 1; done\n", "1:(top level)"},
		// What a waiting body may do.
		{"output and an unchecked counter", "until curl -fs x; do\n  echo \"waiting ($tries)\" >&2\n  tries=$((tries + 1))\n  ((tries++)) || true\n  sleep 1\ndone\n", "1:(top level)"},
		{"a function that says it logs", "until curl -fs x; do log::info waiting; sleep 1; done\n", "1:(top level)"},
		{"a function of the file that sleeps", "pause() { printf .; sleep 2; }\nuntil curl -fs x; do pause; done\n", "2:(top level)"},
		// Ways out that do not leave the loop.
		{"break in a nested loop leaves that loop", "until curl -fs x; do\n  for i in 1 2; do break; done\n  sleep 1\ndone\n", "1:(top level)"},
		{"break in a subshell leaves nothing", "until curl -fs x; do\n  (break)\n  sleep 1\ndone\n", "1:(top level)"},
		{"continue 2 with no outer loop resumes the loop", "until nc -z h 22; do\n  [[ -f skip ]] && continue 2\n  sleep 1\ndone\n", "1:(top level)"},
		{"a nested wait is reported on its own", "for h in a b; do\n  until nc -z \"$h\" 22; do sleep 1; done\ndone\n", "2:(top level)"},

		// Not a wait for the world.
		{"constant condition is unbounded-loop's", "while true; do curl -fs x; sleep 1; done\nuntil false; do sleep 1; done\n", ""},
		{"while read", "while read -r host; do echo \"$host\"; sleep 1; done <hosts\n", ""},
		{"a variable is the script's own state", "until [[ $state == ready ]]; do sleep 1; done\n", ""},
		{"a variable next to a command may be a flag", "until curl -fs x || [[ -n $stop ]]; do sleep 1; done\n", ""},
		{"echo piped to grep reads a variable", "until echo \"$out\" | grep -q ok; do sleep 1; done\n", ""},
		{"a function of the file that reads a variable", "is_done() { [[ $state == done ]]; }\nuntil is_done; do sleep 1; done\n", ""},
		{"the script's own background job", "make &\npid=$!\nwhile kill -0 \"$pid\" 2>/dev/null; do printf .; sleep 1; done\nwhile kill -0 $!; do sleep 1; done\n", ""},
		{"no sleep: work, not a wait", "until curl -fs x; do echo retry; done\n", ""},
		{"other work between the sleeps", "while pgrep -x app >/dev/null; do\n  du -sh /data >>usage.log\n  sleep 60\ndone\n", ""},
		{"a background sleep does not wait", "until curl -fs x; do sleep 1 & done\n", ""},
		{"the body changes what the condition reads", "until [[ -f \"part$i\" ]]; do i=$((i + 1)); sleep 1; done\n", ""},
		// Bounds in the condition.
		{"a counter in the condition", "until curl -fs x || (( tries++ >= 30 )); do sleep 1; done\n", ""},
		{"a numeric comparison in the condition", "while ! pg_isready && [ \"$i\" -lt \"$max\" ]; do sleep 1; i=$((i + 1)); done\n", ""},
		{"a deadline with SECONDS", "until [[ -f x || $SECONDS -gt $deadline ]]; do sleep 1; done\n", ""},
		{"a deadline with date", "while ! nc -z db 5432 && [[ $(date +%s) -lt $end ]]; do sleep 1; done\n", ""},
		{"a function of the file that counts", "tick() { (( ++tries < 30 )); }\nuntil curl -fs x || ! tick; do sleep 1; done\n", ""},
		// Bounds in the body.
		{"break on a counter", "until curl -fs x; do\n  ((tries++ >= 30)) && break\n  sleep 1\ndone\n", ""},
		{"plain break", "until curl -fs x; do\n  if [[ -f stop ]]; then break; fi\n  sleep 1\ndone\n", ""},
		{"exit", "until curl -fs x; do\n  [[ -f stop ]] && exit 1\n  sleep 1\ndone\n", ""},
		{"return", "f() {\n  until curl -fs x; do\n    [[ -f stop ]] && return 1\n    sleep 1\n  done\n}\n", ""},
		{"break 2 from a nested loop", "until curl -fs x; do\n  for i in 1; do [[ -f stop ]] && break 2; done\n  sleep 1\ndone\n", ""},
		{"continue 2 to an outer loop", "for h in a b; do\n  until nc -z \"$h\" 22; do\n    [[ -f skip ]] && continue 2\n    sleep 1\n  done\ndone\n", ""},
		{"a deadline checked before a command bashq cannot read", "until curl -fs x; do\n  (( SECONDS < deadline )) || die timeout\n  sleep 1\ndone\n", ""},
		{"a countdown whose status is tested", "until curl -fs x; do\n  (( --tries )) || fail\n  sleep 1\ndone\n", ""},
		{"a numeric test in the body", "until curl -fs x; do\n  [ \"$tries\" -ge 30 ] && give_up\n  sleep 1\ndone\n", ""},
		{"a function of the file that exits", "check() { [[ -f stop ]] && exit 1; }\nuntil curl -fs x; do check; sleep 1; done\n", ""},
		// Bounds around the loop.
		{"a loop in the background", "{ until [[ -f x ]]; do sleep 1; done; touch y; } &\n", ""},
		{"a function run under timeout", "wait_ready() {\n  until curl -fs x; do sleep 1; done\n}\nexport -f wait_ready\ntimeout 60 bash -c wait_ready\n", ""},
		{"a function run in the background", "watch_db() {\n  until nc -z db 5432; do sleep 1; done\n}\nwatch_db &\n", ""},
		{"a loop in a string is not a loop", "timeout 60 bash -c 'until curl -fs x; do sleep 1; done'\n", ""},
	})
	fs, _ := checktest.Findings(t, "polling-without-timeout", "set -e\n  until curl -fsS \"$url/health\"; do sleep 2; done\n", "")
	if len(fs) != 1 {
		t.Fatalf("findings = %+v", fs)
	}
	if f := fs[0]; f.Line != 2 || f.Col != 3 || f.Severity != "warning" ||
		f.Message != "this loop waits for curl with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS" {
		t.Errorf("finding = %+v", f)
	}
	for script, what := range map[string]string{
		"until [[ -f /run/app/ready ]]; do sleep 1; done\n":               "/run/app/ready",
		"until [[ -f $marker ]]; do sleep 1; done\n":                      "a file",
		"while kill -0 \"$(<app.pid)\"; do sleep 1; done\n":               "a process",
		"until [ -n \"$(docker ps -q -f name=db)\" ]; do sleep 1; done\n": "docker",
		"until sudo -u postgres pg_isready; do sleep 1; done\n":           "pg_isready",
		"until timeout -k 1 5 nc -z db 5432; do sleep 1; done\n":          "nc",
		"until : 2>/dev/null </dev/tcp/db/5432; do sleep 1; done\n":       "/dev/tcp",
	} {
		fs, _ := checktest.Findings(t, "polling-without-timeout", script, "")
		if want := "this loop waits for " + what + " with"; len(fs) != 1 || !strings.HasPrefix(fs[0].Message, want) {
			t.Errorf("%q: findings = %+v, want %q", script, fs, want)
		}
	}
}
