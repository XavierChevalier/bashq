package unsafemktemp

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestUnsafeMktemp(t *testing.T) {
	checktest.Cases(t, "unsafe-mktemp", "", []checktest.Case{
		{"mktemp -u", "tmp=$(mktemp -u)\n", "1:(top level)"},
		{"in a cluster and long", "f() {\n  a=$(mktemp -du)\n  b=$(mktemp --dry-run /tmp/x.XXXX)\n}\n", "2:f 3:f"},
		{"mktemp that creates", "a=$(mktemp)\nb=$(mktemp -d)\nc=$(mktemp -p /usr/tmp x.XXXX)\nd=$(mktemp --suffix=.run)\n", ""},
	})
	fs, _ := checktest.Findings(t, "unsafe-mktemp", "mktemp -u\n", "")
	if f := fs[0]; f.Message != "mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory)" {
		t.Errorf("message = %q", f.Message)
	}
}
