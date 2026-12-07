package hardcodedip

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestHardcodedIP(t *testing.T) {
	checktest.Cases(t, "hardcoded-ip", "", []checktest.Case{
		{"ssh to an address", "ssh deploy@10.0.4.12 uptime\n", "1:(top level)"},
		{"assignment and URL", "f() {\n  local db=192.168.1.20\n  curl \"http://172.16.0.5:8080/health\"\n}\n", "2:f 3:f"},
		{"heredoc config", "cat >/etc/hosts.app <<EOF\n10.1.2.3 db\nEOF\n", "2:(top level)"},
		{"ipv6", "ping -6 fd00:1234::17\nip addr add 2a01:4f8:c17:b8f::2/64 dev eth0\n", "1:(top level) 2:(top level)"},
		{"special addresses", "nc -l 0.0.0.0 80\ncurl http://127.0.0.1:8080\ncurl http://169.254.169.254/latest\nping ::1\n", ""},
		{"netmasks and documentation", "ifconfig eth0 netmask 255.255.255.0\nping 192.0.2.10\nping 203.0.113.7\nping 2001:db8::1\n", ""},
		{"versions", "VERSION=1.2.3.4\ncurl -fsSLO \"https://x.io/app-1.2.3.4.tgz\"\ntool --version 2.0.0.1\necho v1.2.3.4\n", ""},
		{"not an address", "echo 300.1.2.3\necho 1.2.3\ndeploy::main\necho 12:30:45\necho aa:bb:cc:dd:ee:ff\n", ""},
		{"in a comment", "# the db is on 10.0.0.5\necho hi\n", ""},
		{"one per line", "ping 10.0.0.1 10.0.0.2\n", "1:(top level)"},
	})
	fs, _ := checktest.Findings(t, "hardcoded-ip", "ssh 10.0.4.12\n", "")
	if f := fs[0]; f.Message != "10.0.4.12 is an IP address written in the code: take it from the configuration, or use a DNS name" {
		t.Errorf("message = %q", f.Message)
	}
}
