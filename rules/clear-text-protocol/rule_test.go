package cleartextprotocol

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestClearTextProtocol(t *testing.T) {
	checktest.Cases(t, "clear-text-protocol", "", []checktest.Case{
		{"curl http", "curl -fsSL http://example.com/install.sh -o i.sh\n", "1:(top level)"},
		{"wget ftp", "f() {\n  wget \"ftp://mirror.example.com/$file\"\n}\n", "2:f"},
		{"git clone", "git clone http://git.example.com/r.git\ngit remote add origin http://git.example.com/r.git\n", "1:(top level) 2:(top level)"},
		{"pip index", "pip install --index-url http://pypi.example.com/simple x\npip install -i http://pypi.example.com/simple y\n", "1:(top level) 2:(top level)"},
		{"glued index", "pip install --extra-index-url=http://pypi.example.com/simple x\n", "1:(top level)"},
		{"npm registry", "npm install --registry http://npm.example.com\nnpm config set registry http://npm.example.com\n", "1:(top level) 2:(top level)"},
		{"clear-text tools", "telnet host 23\nftp host\n", "1:(top level) 2:(top level)"},
		{"https", "curl https://example.com\ngit clone https://x/r.git\nsftp host\n", ""},
		{"local addresses", "curl http://localhost:8080/health\ncurl http://127.0.0.1/x\ncurl \"http://[::1]:9000\"\ncurl http://web.localhost/\n", ""},
		{"text", "echo 'curl http://example.com'\n# wget http://x\ncat <<EOF\nhttp://x\nEOF\n", ""},
		{"a variable host", "curl \"http://${host}:8080/health\"\n", "1:(top level)"},
	})
	fs, _ := checktest.Findings(t, "clear-text-protocol", "curl http://example.com\n", "")
	if f := fs[0]; f.Col != 6 || f.Severity != "warning" || f.Message != "http:// sends and receives in clear text: anyone on the network can read or change it; use https" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "clear-text-protocol", "telnet host\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "telnet sends and receives in clear text, passwords included: use ssh" {
		t.Errorf("finding = %+v", f)
	}
}
