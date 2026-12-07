package hardcodedsecret

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestHardcodedSecret(t *testing.T) {
	checktest.Cases(t, "hardcoded-secret", "", []checktest.Case{
		{"password variable", "DB_PASSWORD=hunter2\n", "1:(top level)"},
		{"token in a local", "f() {\n  local api_token='abc123'\n}\n", "2:f"},
		{"export", "export GITHUB_TOKEN=\"abc\"\n", "1:(top level)"},
		{"api key", "API_KEY=abc\napikey=def\n", "1:(top level) 2:(top level)"},
		{"from the environment", "DB_PASSWORD=\"${DB_PASSWORD:?}\"\nTOKEN=$(vault read x)\n", ""},
		{"empty", "PASSWORD=\n", ""},
		{"not a secret name", "TOKEN_FILE=/run/token\nPASSWORD_URL=https://x\nPWD=/srv\n", ""},
		{"passwd is the file", "cat_passwd='getent passwd'\n", ""},
		{"option", "mysql --password=hunter2 db\n", "1:(top level)"},
		{"option from a variable", "mysql --password=\"$pw\" db\n", ""},
		{"aws key anywhere", "aws configure set key AKIAIOSFODNN7EXAMPLE\n", "1:(top level)"},
		{"github token in a heredoc", "cat <<EOF\ntoken: ghp_" + strings.Repeat("a", 36) + "\nEOF\n", "2:(top level)"},
		{"private key", "echo '-----BEGIN RSA PRIVATE KEY-----'\n", "1:(top level)"},
		{"password in a URL", "git clone https://bob:s3cret@git.example.com/r.git\n", "1:(top level)"},
		{"user without password in a URL", "git clone https://bob@git.example.com/r.git\n", ""},
		{"URL with a variable", "curl \"https://bob:${pw}@x\"\n", ""},
		{"in a comment", "# key: AKIAIOSFODNN7EXAMPLE\n", "1:(top level)"},
		{"one per line", "PASSWORD=AKIAIOSFODNN7EXAMPLE\n", "1:(top level)"},
	})
	fs, _ := checktest.Findings(t, "hardcoded-secret", "DB_PASSWORD=hunter2\n", "")
	if f := fs[0]; f.Severity != "error" || f.Message != "DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store" {
		t.Errorf("finding = %+v", f)
	}
}
