package waitwithoutstatus

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestWaitWithoutStatus(t *testing.T) {
	checktest.Cases(t, "wait-without-status", "", []checktest.Case{
		{"status ignored", "build &\npid=$!\nwait \"$pid\"\necho done\n", "3:(top level)"},
		{"in an if", "build &\nif ! wait \"$!\"; then exit 1; fi\n", ""},
		{"in a list", "build &\npid=$!\nwait \"$pid\" || exit 1\n", ""},
		{"in a while", "a &\nb &\nwhile wait -n; do :; done\n", ""},
		{"$? read next", "build &\npid=$!\nwait \"$pid\"\nrc=$?\n", ""},
		{"$? on the same line", "build &\npid=$!\nwait \"$pid\"; rc=$?\n", ""},
		{"errexit stops on failure", "#!/bin/bash\nset -euo pipefail\nbuild &\npid=$!\nwait \"$pid\"\n", ""},
		{"wait -n ignored", "a &\nb &\nwait -n\n", "3:(top level)"},
		{"in a function", "f() {\n  build &\n  wait \"$!\"\n}\n", "3:f"},
		{"wait alone always returns 0, even under errexit", "#!/bin/bash\nset -e\na &\nb &\nwait\n", "5:(top level)"},
		{"wait alone in an if still returns 0", "a &\nif wait; then echo ok; fi\n", "2:(top level)"},
		{"wait alone with no job is no-op", "wait\n", ""},
	})
	fs, _ := checktest.Findings(t, "wait-without-status", "a &\nwait \"$!\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "the status of wait is not checked: a failed background command goes unnoticed; use wait \"$pid\" || …, or set -e" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "wait-without-status", "a &\nwait\n", "")
	if f := fs[0]; f.Message != "wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it" {
		t.Errorf("finding = %+v", f)
	}
}
