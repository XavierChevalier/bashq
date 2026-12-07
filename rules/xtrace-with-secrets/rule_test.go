package xtracewithsecrets

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestXtraceWithSecrets(t *testing.T) {
	checktest.Cases(t, "xtrace-with-secrets", "", []checktest.Case{
		{"set -x then a token", "set -x\ncurl -H \"Authorization: $TOKEN\" https://x\n", "1:(top level)"},
		{"set +x around the secret", "set -x\nmake\nset +x\nlogin \"$TOKEN\"\n", ""},
		{"turned on again", "set -x\nset +x\nlogin \"$TOKEN\"\nset -x\nuse \"$API_KEY\"\n", "4:(top level)"},
		{"long form", "set -o xtrace\nDB_PASSWORD=$(cat pw)\n", "1:(top level)"},
		{"grouped flags", "set -eux\nlogin \"$TOKEN\"\n", "1:(top level)"},
		{"in a function", "f() {\n  set -x\n  login \"$TOKEN\"\n}\n", "2:f"},
		{"shebang -x", "#!/bin/bash -x\nlogin \"$TOKEN\"\n", "1:"},
		{"no secret", "set -x\nmake \"$target\"\n", ""},
		{"one finding per set -x", "set -x\nlogin \"$TOKEN\"\nuse \"$SECRET\"\n", "1:(top level)"},
	})
	fs, _ := checktest.Findings(t, "xtrace-with-secrets", "set -x\nlogin \"$TOKEN\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "set -x prints the commands it runs, TOKEN included: turn it off (set +x) around the secrets" {
		t.Errorf("finding = %+v", f)
	}
}
