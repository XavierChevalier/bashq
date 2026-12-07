package insecurerandom

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestInsecureRandom(t *testing.T) {
	checktest.Cases(t, "insecure-random", "", []checktest.Case{
		{"a password", "password=\"pw$RANDOM$RANDOM\"\n", "1:(top level)"},
		{"a local salt", "f() {\n  local salt=$((RANDOM % 1000))\n}\n", "2:f"},
		{"a temp file", "out=/tmp/build.$RANDOM\necho x > \"/tmp/x-${RANDOM}.log\"\n", "1:(top level) 2:(top level)"},
		{"hashed into a token", "echo \"$RANDOM\" | md5sum\n", "1:(top level)"},
		{"ordinary uses", "sleep $((RANDOM % 5))\nport=$((30000 + RANDOM % 1000))\nid=$RANDOM\n", ""},
		{"SRANDOM is cryptographic", "token=$SRANDOM$SRANDOM\n", ""},
	})
	fs, _ := checktest.Findings(t, "insecure-random", "token=$RANDOM\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "$RANDOM makes token: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32)" {
		t.Errorf("finding = %+v", f)
	}
}
