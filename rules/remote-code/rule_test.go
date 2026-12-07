package remotecode

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestRemoteCode(t *testing.T) {
	checktest.Cases(t, "remote-code", "", []checktest.Case{
		{"curl | bash", "curl -fsSL https://x.sh | bash\n", "1:(top level)"},
		{"wget | sudo sh", "f() {\n  wget -qO- https://x.sh | sudo -E sh -s -- --yes\n}\n", "2:f"},
		{"through another stage", "curl -s https://x | tee log | bash\n", "1:(top level)"},
		{"python from stdin", "curl -s https://x.py | python3 -\n", "1:(top level)"},
		{"bash <(curl)", "bash <(curl -s https://x.sh)\n", "1:(top level)"},
		{"source <(curl)", "source <(curl -s https://x.sh)\n. <(wget -qO- https://y.sh)\n", "1:(top level) 2:(top level)"},
		{"eval $(curl)", "eval \"$(curl -s https://x.sh)\"\n", "1:(top level)"},
		{"bash -c $(curl)", "bash -c \"$(curl -fsSL https://x.sh)\"\n", "1:(top level)"},
		{"bash < <(curl)", "bash < <(curl -s https://x.sh)\n", "1:(top level)"},
		{"curl to a file", "curl -fsSLo install.sh https://x.sh\nbash install.sh\n", ""},
		{"curl | jq", "curl -s https://api | jq .name\n", ""},
		{"curl | python -m json.tool", "curl -s https://api | python3 -m json.tool\n", ""},
		{"bash -c reading stdin is no code", "curl -s https://x | bash -c 'wc -l'\n", ""},
		{"cat | bash", "cat local.sh | bash\n", ""},
	})
	fs, _ := checktest.Findings(t, "remote-code", "curl https://x | bash\n", "")
	if fs[0].Severity != "error" {
		t.Errorf("severity = %s", fs[0].Severity)
	}
}
