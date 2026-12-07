package relativepathentry

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestRelativePathEntry(t *testing.T) {
	checktest.Cases(t, "relative-path-entry", "", []checktest.Case{
		{"dot first", "PATH=.:$PATH\n", "1:(top level)"},
		{"trailing colon", "PATH=\"$PATH:\"\n", "1:(top level)"},
		{"empty in the middle", "PATH=/usr/bin::/bin\n", "1:(top level)"},
		{"leading colon", "PATH=:/usr/bin\n", "1:(top level)"},
		{"export of a relative entry", "f() {\n  export PATH=bin:$PATH\n}\n", "2:f"},
		{"prefix assignment", "PATH=./tools make\n", "1:(top level)"},
		{"quoted tilde is not expanded", "PATH=\"~/bin:$PATH\"\n", "1:(top level)"},
		{"absolute and expansions", "PATH=/opt/bin:$PATH\nPATH=\"$HOME/bin:$PATH\"\nPATH=~/bin:$PATH\nPATH=\"$PATH:${HOME}/.local/bin\"\n", ""},
		{"append", "PATH+=:/opt/bin\nPATH+=\":$HOME/bin\"\n", ""},
		{"append of a relative entry", "PATH+=:bin\n", "1:(top level)"},
		{"other variables", "MANPATH=:/usr/share/man\nCDPATH=.:~\n", ""},
	})
	fs, _ := checktest.Findings(t, "relative-path-entry", "PATH=.:$PATH\n", "")
	if f := fs[0]; f.Message != "PATH has the relative entry .: commands are looked up in the current directory; use absolute directories only" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = checktest.Findings(t, "relative-path-entry", "PATH=$PATH:\n", "")
	if f := fs[0]; f.Message != "PATH has an empty entry: commands are looked up in the current directory; use absolute directories only" {
		t.Errorf("message = %q", f.Message)
	}
}
