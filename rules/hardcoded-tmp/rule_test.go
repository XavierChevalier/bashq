package hardcodedtmp

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestHardcodedTmp(t *testing.T) {
	checktest.Cases(t, "hardcoded-tmp", "", []checktest.Case{
		{"redirection", "echo x > /tmp/out.log\n", "1:(top level)"},
		{"assignment", "f() {\n  local log=/tmp/app-$$.log\n}\n", "2:f"},
		{"argument", "rm -f \"/var/tmp/lock\"\n", "1:(top level)"},
		{"dev shm", "cp a /dev/shm/a\n", "1:(top level)"},
		{"mktemp template", "mktemp /tmp/app.XXXXXX\nmktemp -p /tmp\n", ""},
		{"the directory itself", "cd /tmp\nTMPDIR=/tmp\n", ""},
		{"default of an expansion", "dir=\"${TMPDIR:-/tmp/app}\"\n", ""},
		{"from a variable", "echo x > \"$tmp/out\"\n", ""},
		{"heredoc body is text", "cat <<EOF\nwrite to /tmp/x\nEOF\n", ""},
		{"elsewhere in the path", "cp a /srv/tmp/a\n", ""},
	})
	fs, _ := checktest.Findings(t, "hardcoded-tmp", "echo x > /tmp/out.log\n", "")
	if f := fs[0]; f.Col != 10 || f.Message != "/tmp/out.log is a fixed path in /tmp, where any user can create it first: make it with mktemp" {
		t.Errorf("finding = %+v", f)
	}
}
