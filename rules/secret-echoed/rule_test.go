package secretechoed

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSecretEchoed(t *testing.T) {
	checktest.Cases(t, "secret-echoed", "", []checktest.Case{
		{"echo a token", "echo \"token: $GITHUB_TOKEN\"\n", "1:(top level)"},
		{"to stderr", "f() {\n  printf 'pw=%s\\n' \"${db_password}\" >&2\n}\n", "2:f"},
		{"to a log", "echo \"$API_KEY\" >> /var/log/deploy.log\n", "1:(top level)"},
		{"logger", "logger \"using $SECRET\"\n", "1:(top level)"},
		{"an alternate value never prints the secret", "echo \"token: ${GITHUB_TOKEN:+set}\"\necho \"${API_KEY+given}\"\n", ""},
		{"but its word can", "echo \"${GITHUB_TOKEN:+$GITHUB_TOKEN}\"\n", "1:(top level)"},
		{"piped to a command", "echo \"$TOKEN\" | docker login -u bot --password-stdin r\nprintf '%s' \"$PASSWORD\" | sudo -S true\n", ""},
		{"written to a file", "echo \"$TOKEN\" > \"$HOME/.token\"\nprintf '%s\\n' \"$PASSWORD\" >> .env\n", ""},
		{"printf -v", "printf -v auth 'Bearer %s' \"$TOKEN\"\n", ""},
		{"not a secret", "echo \"$TOKEN_FILE $user\"\n", ""},
		{"the length", "echo \"${#PASSWORD} characters\"\n", "1:(top level)"},
		{"captured by a substitution", "auth=$(echo -n \"bot:$TOKEN\")\n", ""},
	})
	fs, _ := checktest.Findings(t, "secret-echoed", "echo \"$GITHUB_TOKEN\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value" {
		t.Errorf("finding = %+v", f)
	}
}
