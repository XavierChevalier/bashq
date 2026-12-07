package exittrapstatus

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestExitTrapStatus(t *testing.T) {
	checktest.Cases(t, "exit-trap-status", "", []checktest.Case{
		// Reported: the trap turns a failed run into a success.
		{"exit 0 in the trap string", "trap 'rm -rf \"$tmp\"; exit 0' EXIT\n", "1:(top level)"},
		{"exit 0 in the handler function", "cleanup() {\n  rm -rf \"$tmp\"\n  exit 0\n}\ntrap cleanup EXIT\n", "3:cleanup"},
		{"exit 0 in a function the handler calls", "finish() {\n  exit 0\n}\ncleanup() {\n  rm -rf \"$tmp\"\n  finish\n}\ntrap cleanup EXIT\n", "2:finish"},
		{"handler defined after the trap", "trap cleanup EXIT\ncleanup() {\n  exit 0\n}\n", "3:cleanup"},
		{"trap on 0", "trap 'rm -f \"$lock\"; exit 0' 0\n", "1:(top level)"},
		{"trap on exit in lower case", "trap 'exit 0' exit\n", "1:(top level)"},
		{"EXIT among other signals", "trap 'exit 0' INT TERM EXIT\n", "1:(top level)"},
		{"trap -- action EXIT", "trap -- 'exit 0' EXIT\n", "1:(top level)"},
		{"a trap set in a function", "main() {\n  trap 'exit 0' EXIT\n}\n", "2:main"},
		{"a multi-line trap string", "trap '\n  rm -rf \"$tmp\"\n  exit 0\n' EXIT\n", "3:(top level)"},
		{"a double-quoted trap string", "trap \"rm -f \\\"$tmp\\\"; exit 0\" EXIT\n", "1:(top level)"},
		{"an early exit 0 when there is nothing to remove", "cleanup() {\n  [[ -n ${tmp:-} ]] || exit 0\n  rm -rf \"$tmp\"\n}\ntrap cleanup EXIT\n", "2:cleanup"},
		{"exit 0 under a condition that is not the status", "cleanup() {\n  local rc=$?\n  [[ -d $tmp ]] || exit 0\n  rm -rf \"$tmp\"\n  exit \"$rc\"\n}\ntrap cleanup EXIT\n", "3:cleanup"},
		{"exit 0 in a loop of the handler", "cleanup() {\n  for pid in $(jobs -p); do\n    kill \"$pid\" || exit 0\n  done\n}\ntrap cleanup EXIT\n", "3:cleanup"},
		{"exit 256 is exit 0", "trap 'exit 256' EXIT\n", "1:(top level)"},
		{"exit \"0\" and command exit 0", "trap 'exit \"0\"' EXIT\ncleanup() {\n  command exit 0\n}\ntrap cleanup EXIT\n", "1:(top level) 3:cleanup"},
		{"exit $? after rm", "trap 'rm -f \"$lock\"; exit $?' INT TERM EXIT\n", "1:(top level)"},
		{"exit $? after the status is saved", "cleanup() {\n  local rc=$?\n  rm -rf \"$tmp\"\n  exit $?\n}\ntrap cleanup EXIT\n", "4:cleanup"},
		{"exit $? after an assignment", "trap 'rc=$?; exit \"$?\"' EXIT\n", "1:(top level)"},
		{"exit $? after local", "cleanup() {\n  local rc=$?\n  exit $?\n}\ntrap cleanup EXIT\n", "3:cleanup"},
		{"exit 0 after rm &&", "trap 'rm -f \"$lock\" && exit 0' EXIT\n", "1:(top level)"},
		{"exit $? after a function that does not hand the status on", "cleanup() {\n  rm -rf \"$tmp\"\n}\ntrap 'cleanup; exit $?' EXIT\n", "4:(top level)"},
		{"$? expanded when a double-quoted trap is set", "trap \"rm -f $lock; exit $?\" EXIT\n", "1:(top level)"},
		{"$? alone in a double-quoted trap", "trap \"exit $?\" EXIT\n", "1:(top level)"},
		{"one finding for an exit two traps run", "cleanup() {\n  exit 0\n}\ntrap cleanup EXIT\ntrap 'cleanup' 0\n", "2:cleanup"},

		// Not reported: the script's status is kept.
		{"a handler without exit", "trap 'rm -rf \"$tmp\"' EXIT\ncleanup() {\n  rm -rf \"$tmp\"\n}\ntrap cleanup EXIT\n", ""},
		{"a bare exit keeps the status", "trap 'rm -rf \"$tmp\"; exit' EXIT\ncleanup() {\n  rm -rf \"$tmp\"\n  exit\n}\ntrap cleanup EXIT\n", ""},
		{"exit with the status saved first", "trap 'rc=$?; rm -rf \"$tmp\"; exit \"$rc\"' EXIT\n", ""},
		{"exit with the status saved in a local", "cleanup() {\n  local rc=$?\n  rm -rf \"$tmp\"\n  exit \"$rc\"\n}\ntrap cleanup EXIT\n", ""},
		{"exit $? as the first command", "trap 'exit $?' EXIT\n", ""},
		{"an escaped $? in a double-quoted trap is read when it runs", "trap \"exit \\$?\" EXIT\n", ""},
		{"exit 1 keeps a failure a failure", "cleanup() {\n  rm -rf \"$tmp\" || exit 1\n}\ntrap cleanup EXIT\ntrap 'exit 1' EXIT\n", ""},
		{"exit with a variable", "trap 'exit \"$status\"' EXIT\n", ""},
		{"exit in a subshell of the handler", "trap '(exit 0); x=$(exit 0); true | exit 0; exit 0 &' EXIT\n", ""},
		{"a handler whose body is a subshell", "cleanup() (\n  exit 0\n)\ntrap cleanup EXIT\n", ""},
		{"return in a handler function", "cleanup() {\n  rm -rf \"$tmp\"\n  return 0\n}\ntrap cleanup EXIT\n", ""},
		{"exit 0 when the saved status is 0", "cleanup() {\n  local rc=$?\n  rm -rf \"$tmp\"\n  if (( rc == 0 )); then\n    exit 0\n  fi\n  exit \"$rc\"\n}\ntrap cleanup EXIT\n", ""},
		{"exit 0 in the else of a test on the status", "trap 'rc=$?; if [[ $rc -ne 0 ]]; then exit \"$rc\"; else exit 0; fi' EXIT\n", ""},
		{"exit 0 under a test of $?", "trap '[[ $? -eq 0 ]] && exit 0' EXIT\n", ""},
		{"the status passed to the handler", "trap 'cleanup $?' EXIT\ncleanup() {\n  local rc=$1\n  (( rc == 0 )) && exit 0\n  exit \"$rc\"\n}\n", ""},
		{"exit $? after a function that returns the status", "cleanup() {\n  local rc=$?\n  rm -rf \"$tmp\"\n  return \"$rc\"\n}\ntrap 'cleanup; exit $?' EXIT\n", ""},
		{"exit $? after a command of another file", "trap 'lib::cleanup; exit $?' EXIT\n", ""},
		{"exit $? after wait: the job's status, or 0 for a bare wait", "trap 'kill \"$pid\"; wait \"$pid\"; exit $?' EXIT\ntrap 'kill \"$pid\"; wait; exit $?' EXIT\n", "2:(top level)"},
		{"exit $? when the cleanup fails", "trap 'rm -rf \"$tmp\" || exit $?' EXIT\n", ""},
		{"INT and TERM handlers", "trap 'exit 130' INT\ntrap 'rm -f \"$lock\"; exit 0' TERM\n", ""},
		{"SIGEXIT is not a signal of bash", "trap 'exit 0' SIGEXIT\n", ""},
		{"trap reset and printed", "trap - EXIT\ntrap -p EXIT\ntrap EXIT\n", ""},
		{"an exit 0 the handler does not call", "usage() {\n  echo usage\n  exit 0\n}\ncleanup() {\n  rm -rf \"$tmp\"\n}\ntrap cleanup EXIT\n", ""},
		{"a handler in a variable", "trap \"$on_exit\" EXIT\n", ""},
		{"a handler of another file", "trap test::_on_exit EXIT\n", ""},
		{"a trap in a string", "echo \"trap 'exit 0' EXIT\"\n", ""},
		{"a trap in a mock body", "mock curl <<'EOF'\ntrap 'exit 0' EXIT\nEOF\n", ""},
	})
	fs, _ := checktest.Findings(t, "exit-trap-status", "f() {\n  trap 'rm -rf \"$tmp\"; exit 0' EXIT\n}\n", "")
	if f := fs[0]; f.Col != 24 || f.Severity != "warning" ||
		f.Message != "exit 0 in the EXIT trap replaces the script's status: a failed run exits 0; save the status first, rc=$?, and exit \"$rc\"" {
		t.Errorf("finding = %+v", f)
	}
	// The column of an exit in a double-quoted string counts the backslashes.
	fs, _ = checktest.Findings(t, "exit-trap-status", "trap \"rm -f \\\"$tmp\\\"; exit 0\" EXIT\n", "")
	if f := fs[0]; f.Col != 23 {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "exit-trap-status", "trap 'rm -f \"$lock\"; exit $?' EXIT\n", "")
	if f := fs[0]; f.Col != 22 || f.Message != "exit $? in the EXIT trap exits with the status of the command before it: a failed run exits 0 once that command succeeds; save the status first, rc=$?, and exit \"$rc\"" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "exit-trap-status", "trap \"exit $?\" EXIT\n", "")
	if f := fs[0]; f.Col != 7 || f.Message != "exit $? in a double-quoted EXIT trap takes the status of when the trap was set: a failed run exits 0; single-quote the trap, save the status first, rc=$?, and exit \"$rc\"" {
		t.Errorf("finding = %+v", f)
	}
}
