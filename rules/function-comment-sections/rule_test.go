package functioncommentsections

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionCommentSections(t *testing.T) {
	checktest.Cases(t, "function-comment-sections", "", []checktest.Case{
		{"comment says nothing of the arguments", "# Copies a file.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", "2:cp_file"},
		{"Arguments section", "# Copies a file.\n# Arguments:\n#   source, destination\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"placeholders", "# Copies <src> to <dst>.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"dollar one", "# Copies $1 to $2.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"no argument read", "# Prints the date.\nnow() {\n  date\n}\n", ""},
		{"no comment: function-comment's job", "cp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"all the arguments", "# Runs a command.\nrun() {\n  \"$@\"\n}\n", "2:run"},
		{"shift", "# Parses options.\nparse() {\n  shift\n}\n", "2:parse"},
		{"directive above is skipped", "# Copies $1.\n# shellcheck disable=SC2034\ncp_file() {\n  cp \"$1\" x\n}\n", ""},
		{"arguments of a nested function", "# Does a thing.\nouter() {\n  # Inner.\n  inner() { echo \"$1\"; }\n}\n", "4:inner"},
	})
	fs, _ := checktest.Findings(t, "function-comment-sections", "# Copies a file.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", "")
	if f := fs[0]; f.Severity != "note" || f.EndLine != 4 ||
		f.Message != "the comment of cp_file does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>)" {
		t.Errorf("finding = %+v", f)
	}
}
