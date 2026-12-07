package networktimeout

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestNetworkTimeout(t *testing.T) {
	checktest.Cases(t, "network-timeout", "", []checktest.Case{
		{"curl without timeout", "curl -fsS https://x\n", "1:(top level)"},
		{"curl --max-time", "curl --max-time 5 https://x\ncurl --max-time=5 https://x\n", ""},
		{"curl -m", "curl -fsS -m 5 https://x\ncurl -m5 https://x\n", ""},
		{"curl --connect-timeout alone: a silent server hangs it", "curl --connect-timeout 3 https://x\ncurl --connect-timeout 3 -m 30 https://x\n", "1:(top level)"},
		{"wget without timeout", "wget -qO- https://x\n", "1:(top level)"},
		{"wget timeouts", "wget --timeout=5 https://x\nwget -T 5 https://x\nwget --read-timeout 5 https://x\n", ""},
		{"wget timeouts on the connection alone", "wget --connect-timeout=5 https://x\nwget --dns-timeout=5 https://x\n", "1:(top level) 2:(top level)"},
		{"ssh without timeout", "f() {\n  ssh host true\n}\n", "2:f"},
		{"options in an array constant", "readonly SSH_OPTS=(-o ConnectTimeout=10)\nf() {\n  ssh \"${SSH_OPTS[@]}\" host true\n}\n", ""},
		{"curl options in a variable", "CURL_OPTS='--max-time 5'\ncurl $CURL_OPTS https://x\n", ""},
		{"an array without a timeout", "opts=(-p 22)\nssh \"${opts[@]}\" host true\n", "2:(top level)"},
		{"ssh -o ConnectTimeout", "ssh -o ConnectTimeout=5 host true\nssh -oConnectTimeout=5 host\nssh -o 'BatchMode=yes' -o ConnectTimeout=5 host\n", ""},
		{"scp and sftp", "scp a host:b\nsftp host\n", "1:(top level) 2:(top level)"},
		{"scp with timeout", "scp -o ConnectTimeout=5 a host:b\n", ""},
		{"nc without -w", "nc -z host 22\n", "1:(top level)"},
		{"nc -w and ncat -w", "nc -w 3 -z host 22\nncat -w3 host 22\n", ""},
		{"nc listening waits on purpose", "nc -l 8080\n", ""},
		{"timeout wrapper", "timeout 10 curl https://x\ntimeout -k 5 30 ssh host true\n", ""},
		{"through sudo", "sudo curl https://x\n", "1:(top level)"},
		{"a bashx mock is not the real command", "test_x() {\n  bin=\"$(test::mock_command curl 'echo hi')\"\n  PATH=\"$bin:$PATH\" curl -s url\n  mock ssh --exit 3\n  ssh host true\n}\n", ""},
		{"rsync to a host", "rsync -a src/ host:dst/\nrsync -a rsync://host/m dst\n", "1:(top level) 2:(top level)"},
		{"local rsync", "rsync -a src/ dst/\n", ""},
		{"rsync timeouts", "rsync --timeout=30 -a src/ host:dst/\nrsync -e 'ssh -o ConnectTimeout=5' a host:b\n", ""},
		{"rsync --contimeout alone", "rsync --contimeout=5 a host::m\n", "1:(top level)"},
		{"a string mentioning curl", "echo 'curl https://x'\n", ""},
	})
	fs, _ := checktest.Findings(t, "network-timeout", "f() {\n  curl -fsS https://x\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != "curl has no timeout: it hangs the script when the other end does not answer; add --max-time" {
		t.Errorf("finding = %+v", f)
	}
}
