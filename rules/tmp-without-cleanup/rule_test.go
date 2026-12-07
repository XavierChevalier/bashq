package tmpwithoutcleanup

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTmpWithoutCleanup(t *testing.T) {
	checktest.Cases(t, "tmp-without-cleanup", "", []checktest.Case{
		{"mktemp without trap", "tmp=$(mktemp)\necho x >\"$tmp\"\n", "1:(top level)"},
		{"trap EXIT removing it", "tmp=$(mktemp -d)\ntrap 'rm -rf \"$tmp\"' EXIT\n", ""},
		{"trap set before", "trap 'rm -f \"${tmp:-}\"' EXIT\ntmp=$(mktemp)\n", ""},
		{"trap 0", "tmp=$(mktemp)\ntrap 'rm -f \"$tmp\"' 0\n", ""},
		{"trap action in a variable bashq cannot read", "tmp=$(mktemp)\ntrap \"${CLEANUP}\" 0 INT\n", ""},
		{"trap calling a cleanup function", "cleanup() { rm -rf \"$work\"; }\ntrap cleanup EXIT\nwork=\"$(mktemp -d)\"\n", ""},
		{"trap on INT only misses the normal exit", "tmp=$(mktemp)\ntrap 'rm -f \"$tmp\"' INT TERM\n", "1:(top level)"},
		{"trap EXIT about something else", "tmp=$(mktemp)\ntrap 'echo bye' EXIT\n", "1:(top level)"},
		{"in a function, local", "f() {\n  local dir\n  dir=$(mktemp -d)\n}\n", "3:f"},
		{"trap RETURN misses exit, set -e and Ctrl-C", "f() {\n  local dir\n  dir=$(mktemp -d)\n  trap 'rm -rf \"$dir\"' RETURN\n}\n", "3:f"},
		{"trap RETURN and trap EXIT", "trap 'rm -rf \"${dir:-}\"' EXIT\nf() {\n  dir=$(mktemp -d)\n  trap 'rm -rf \"$dir\"' RETURN\n}\n", ""},
		{"one finding per variable", "tmp=$(mktemp)\ntmp=$(mktemp)\n", "1:(top level)"},
		{"mktemp printed, not kept", "echo \"$(mktemp -u)\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "tmp-without-cleanup", "tmp=$(mktemp)\n", "")
	if f := fs[0]; f.Message != "tmp holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf \"$tmp\"' EXIT" {
		t.Errorf("message = %q", f.Message)
	}
}
