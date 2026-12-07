package backgroundnotwaited

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestBackgroundNotWaited(t *testing.T) {
	checktest.Cases(t, "background-not-waited", "", []checktest.Case{
		{"never waited", "sync_files &\necho done\n", "1:(top level)"},
		{"wait after", "sync_files &\nbuild\nwait\n", ""},
		{"wait for its pid", "f() {\n  sync_files &\n  local pid=$!\n  wait \"$pid\"\n}\n", ""},
		{"wait before does not count", "wait\nsync_files &\n", "2:(top level)"},
		{"in a loop, waited after", "for h in a b; do\n  ping_host \"$h\" &\ndone\nwait\n", ""},
		{"disowned on purpose", "server &\ndisown\n", ""},
		{"killed later", "spinner &\npid=$!\nwork\nkill \"$pid\"\n", ""},
		{"detached with nohup or setsid", "nohup server >/dev/null 2>&1 &\nsetsid worker &\n", ""},
		{"wait -n", "a &\nb &\nwait -n\n", ""},
		{"each one reported", "a &\nb &\n", "1:(top level) 2:(top level)"},
	})
	fs, _ := checktest.Findings(t, "background-not-waited", "f() {\n  sync_files &\n}\n", "")
	if f := fs[0]; f.Line != 2 || f.Function != "f" || f.Message != "command runs in the background and nothing waits for it: its failure goes unnoticed; wait for it, or disown it on purpose" {
		t.Errorf("finding = %+v", f)
	}
}
