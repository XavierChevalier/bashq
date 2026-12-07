package sourcefromuntrusted

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSourceFromUntrusted(t *testing.T) {
	checktest.Cases(t, "source-from-untrusted", "", []checktest.Case{
		{"source from /tmp", "source /tmp/env.sh\n", "1:(top level)"},
		{"dot from /dev/shm", "f() {\n  . \"/dev/shm/$name.sh\"\n}\n", "2:f"},
		{"relative to the current directory", "source ./lib.sh\n. lib/net.sh\nsource \"lib/$name.sh\"\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"bare name searches the PATH", ". config.sh\n", "1:(top level)"},
		{"anchored to the script", "source \"$(dirname \"$0\")/lib.sh\"\n. \"${BASH_SOURCE%/*}/lib.sh\"\nsource \"$SCRIPT_DIR/lib.sh\"\n", ""},
		{"absolute and home", "source /etc/os-release\n. ~/.bashrc\nsource \"$HOME/.env\"\n", ""},
		{"source in a word is text", "echo source ./x\n", ""},
	})
	fs, _ := checktest.Findings(t, "source-from-untrusted", "source /tmp/env.sh\n", "")
	if f := fs[0]; f.Message != "source sources /tmp/env.sh, which any user can write: source files the script owns" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = checktest.Findings(t, "source-from-untrusted", ". lib/net.sh\n", "")
	if f := fs[0]; f.Message != ". sources lib/net.sh from the current directory, not from the script's: anchor it, . \"$(dirname \"${BASH_SOURCE[0]}\")/lib/net.sh\"" {
		t.Errorf("message = %q", f.Message)
	}
	// The path is shown whole, its expansions included, not cut at the
	// first one.
	fs, _ = checktest.Findings(t, "source-from-untrusted", "source \"lib/$name.sh\"\n. /dev/shm/${name}.sh\n", "")
	if f := fs[0]; f.Message != "source sources lib/$name.sh from the current directory, not from the script's: anchor it, source \"$(dirname \"${BASH_SOURCE[0]}\")/lib/$name.sh\"" {
		t.Errorf("message = %q", f.Message)
	}
	if f := fs[1]; f.Message != ". sources /dev/shm/${name}.sh, which any user can write: source files the script owns" {
		t.Errorf("message = %q", f.Message)
	}
}
