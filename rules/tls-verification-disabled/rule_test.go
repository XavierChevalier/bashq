package tlsverificationdisabled

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTLSVerificationDisabled(t *testing.T) {
	checktest.Cases(t, "tls-verification-disabled", "", []checktest.Case{
		{"curl -k", "curl -k https://x\n", "1:(top level)"},
		{"grouped short options", "f() {\n  curl -sSkL https://x\n}\n", "2:f"},
		{"long option", "curl --insecure https://x\n", "1:(top level)"},
		{"k in the value of an option", "curl -okey.txt https://x\ncurl -H k https://x\ncurl -o k https://x\n", ""},
		{"through sudo", "sudo curl -k https://x\n", "1:(top level)"},
		{"wget", "wget --no-check-certificate https://x\n", "1:(top level)"},
		{"git -c", "git -c http.sslVerify=false clone https://x\n", "1:(top level)"},
		{"git config", "git config --global http.sslverify false\n", "1:(top level)"},
		{"GIT_SSL_NO_VERIFY", "export GIT_SSL_NO_VERIFY=1\n", "1:(top level)"},
		{"prefix assignment", "GIT_SSL_NO_VERIFY=true git pull\n", "1:(top level)"},
		{"node", "NODE_TLS_REJECT_UNAUTHORIZED=0 npm ci\n", "1:(top level)"},
		{"python", "f() {\n  local PYTHONHTTPSVERIFY=0\n}\n", "2:f"},
		{"env", "env NODE_TLS_REJECT_UNAUTHORIZED=0 node app.js\n", "1:(top level)"},
		{"variables that keep checking", "NODE_TLS_REJECT_UNAUTHORIZED=1\nPYTHONHTTPSVERIFY=1\n", ""},
		{"git disables whatever the value", "GIT_SSL_NO_VERIFY=false\n", "1:(top level)"},
		{"pip trusted host", "pip install --trusted-host pypi.example.com -r req.txt\n", "1:(top level)"},
		{"npm strict-ssl", "npm config set strict-ssl false\nyarn config set strict-ssl false\n", "1:(top level) 2:(top level)"},
		{"kubectl", "kubectl --insecure-skip-tls-verify get pods\nhelm install x y --insecure-skip-tls-verify=true\n", "1:(top level) 2:(top level)"},
		{"kubectl keeps checking", "kubectl --insecure-skip-tls-verify=false get pods\nnpm config set strict-ssl true\n", ""},
		{"git config true", "git config http.sslVerify true\ngit -c http.sslVerify=true pull\n", ""},
	})
	fs, _ := checktest.Findings(t, "tls-verification-disabled", "wget --no-check-certificate https://x\n", "")
	if f := fs[0]; f.Col != 6 || f.Severity != "error" ||
		f.Message != "wget --no-check-certificate does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.Findings(t, "tls-verification-disabled", "echo 'curl -k'\n# curl -k\n", ""); got != "" {
		t.Errorf("text is not a command: %q", got)
	}
}
