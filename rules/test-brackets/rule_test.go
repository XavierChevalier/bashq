package testbrackets

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTestBrackets(t *testing.T) {
	checktest.Cases(t, "test-brackets", "", []checktest.Case{
		{"single bracket in bash", "#!/bin/bash\nif [ -n \"$1\" ]; then :; fi\n", "2:(top level)"},
		{"test command", "#!/usr/bin/env bash\nf() {\n  test -f x && echo\n}\n", "3:f"},
		{"env -S bash", "#!/usr/bin/env -S bash -e\n[ -d x ] || exit\n", "2:(top level)"},
		{"double brackets", "#!/bin/bash\n[[ -n $1 ]]\n", ""},
		{"sh script is exempt", "#!/bin/sh\n[ -n \"$1\" ]\n", ""},
		{"dash script is exempt", "#!/bin/dash\ntest -f x\n", ""},
		{".sh without shebang may be POSIX", "[ -n \"$1\" ]\n", ""},
		{"zsh has [[", "#!/bin/zsh\n[ -n \"$1\" ]\n", "2:(top level)"},
		{"words in a string", "#!/bin/bash\necho '[ test ]' test\n", ""},
		{"in a command substitution", "#!/bin/bash\nx=$([ -f y ] && echo y)\n", "2:(top level)"},
	})
	fs, _ := checktest.Findings(t, "test-brackets", "#!/bin/bash\n[ -n \"$1\" ]\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "[ in a bash script: use [[ … ]], which does not split words nor expand globs" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.ProjectFindings(t, "test-brackets", map[string]string{"lib.bash": "[ -n \"$1\" ]\n"}, ""); got != "lib.bash:1:(top level)" {
		t.Errorf(".bash without shebang: %q", got)
	}
}
