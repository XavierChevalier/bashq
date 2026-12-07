package filecomment

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFileComment(t *testing.T) {
	checktest.Cases(t, "file-comment", "", []checktest.Case{
		{"no comment", "#!/bin/bash\nset -eu\n", "1:"},
		{"comment after the shebang", "#!/bin/bash\n# Deploys the app.\nset -eu\n", ""},
		{"blank line then comment", "#!/bin/bash\n\n# Deploys the app.\n", ""},
		{"library starting with a comment", "# Network helpers.\nf() { :; }\n", ""},
		{"library without", "f() { :; }\n", "1:"},
		{"directive alone is no comment", "#!/bin/bash\n# shellcheck disable=SC2034\nset -eu\n", "1:"},
		{"comment after a directive", "#!/bin/bash\n# shellcheck shell=bash\n# Deploys the app.\n", ""},
		{"comment further down does not count", "#!/bin/bash\nset -eu\n# Deploys the app.\n", "1:"},
	})
	fs, _ := checktest.Findings(t, "file-comment", "set -eu\n", "")
	if f := fs[0]; f.Function != "" || f.Message != "file does not start with a comment: say what it does, and how to use it" {
		t.Errorf("finding = %+v", f)
	}
}
