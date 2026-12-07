package secretreadvisible

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSecretReadVisible(t *testing.T) {
	checktest.Cases(t, "secret-read-visible", "", []checktest.Case{
		{"read a password", "read -r DB_PASSWORD\n", "1:(top level)"},
		{"read -s", "read -rs DB_PASSWORD\nread -s -r token\n", ""},
		{"a prompt asking for a password", "f() {\n  read -rp 'Password: ' answer\n}\n", "2:f"},
		{"a prompt with -s", "read -srp 'Password: ' answer\n", ""},
		{"an ordinary prompt", "read -rp 'Host: ' host\nread -r line\n", ""},
		{"-s in the value of -p", "read -p '-s' token\n", "1:(top level)"},
	})
	fs, _ := checktest.Findings(t, "secret-read-visible", "read -r DB_PASSWORD\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "read shows DB_PASSWORD on the screen as it is typed: use read -s" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "secret-read-visible", "read -rp 'Password: ' answer\n", "")
	if f := fs[0]; f.Message != "read shows the answer to \"Password: \" on the screen as it is typed: use read -s" {
		t.Errorf("finding = %+v", f)
	}
}
