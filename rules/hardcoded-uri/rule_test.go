package hardcodeduri

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestHardcodedURI(t *testing.T) {
	checktest.Cases(t, "hardcoded-uri", "", []checktest.Case{
		{"written twice", "curl https://api.example.com/v1/users\ncurl https://api.example.com/v1/users\n", "2:(top level)"},
		{"three times", "f() {\n  wget https://x.io/a\n  wget https://x.io/a\n  wget https://x.io/a\n}\n", "3:f 4:f"},
		{"base before an expansion", "curl \"https://x.io/dl/$v/app.tgz\"\ncurl \"https://x.io/dl/${w}.sig\"\n", "2:(top level)"},
		{"a constant", "readonly API=https://api.example.com\ncurl \"$API/users\"\ncurl \"$API/groups\"\n", ""},
		{"different URLs", "curl https://a.io/x\ncurl https://a.io/y\n", ""},
		{"same line", "diff <(curl https://a.io/x) <(curl https://a.io/x)\n", ""},
		{"heredoc and comment", "# see https://a.io/x\ncat <<EOF\nhttps://a.io/x\nEOF\ncurl https://a.io/x\n", ""},
		{"scheme alone", "curl \"http://$host/\"\ncurl \"http://$host/\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "hardcoded-uri", "curl https://a.io/x\ncurl https://a.io/x\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "https://a.io/x is written again (first on line 1): make it a constant" {
		t.Errorf("finding = %+v", f)
	}
}
