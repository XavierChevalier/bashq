package hostkeyverificationdisabled

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestHostKeyVerificationDisabled(t *testing.T) {
	checktest.Cases(t, "host-key-verification-disabled", "", []checktest.Case{
		{"ssh -o", "ssh -o StrictHostKeyChecking=no host true\n", "1:(top level)"},
		{"glued", "f() {\n  scp -oStrictHostKeyChecking=no a host:\n}\n", "2:f"},
		{"space form", "ssh -o 'StrictHostKeyChecking no' host\n", "1:(top level)"},
		{"known hosts to /dev/null", "sftp -o UserKnownHostsFile=/dev/null host\n", "1:(top level)"},
		{"rsync -e", "rsync -a -e \"ssh -o StrictHostKeyChecking=no\" src host:dst\n", "1:(top level)"},
		{"GIT_SSH_COMMAND", "export GIT_SSH_COMMAND='ssh -o StrictHostKeyChecking=no'\n", "1:(top level)"},
		{"one per command", "ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null host\n", "1:(top level)"},
		{"accept-new trusts once", "ssh -o StrictHostKeyChecking=accept-new host\nssh -o StrictHostKeyChecking=yes host\n", ""},
		{"text", "echo 'ssh -o StrictHostKeyChecking=no'\n", ""},
	})
	fs, _ := checktest.Findings(t, "host-key-verification-disabled", "ssh -o StrictHostKeyChecking=no host\n", "")
	if f := fs[0]; f.Col != 8 || f.Severity != "error" || f.Message != "StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked)" {
		t.Errorf("finding = %+v", f)
	}
}
