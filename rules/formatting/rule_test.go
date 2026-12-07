package formatting

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFormatting(t *testing.T) {
	checktest.Cases(t, "formatting", "", []checktest.Case{
		{"spacing", "f() {\n  echo   hi\n}\n", "2:f"},
		{"formatted", "#!/bin/bash\n# Says hi.\nf() {\n  if [[ -n $1 ]]; then\n    echo \"hi $1\" # greet\n  fi\n}\n\nf \"$@\"\n", ""},
		{"heredoc kept", "cat <<EOF\n  as   is\nEOF\n", ""},
		{"then on its own line", "if a\nthen\n  b\nfi\n", "1:(top level)"},
		{"tab indent in 2-space mode", "f() {\n\techo\n}\n", "2:f"},
		{"empty file", "", ""},
	})
	fs, _ := checktest.Findings(t, "formatting", "a\nf() {\n  echo   hi\n}\nb\n", "")
	if f := fs[0]; f.Line != 3 || f.Value != 1 || f.Message != "file is not formatted like shfmt formats it (1 line differs from here): run shfmt -i 2 -w a.sh" {
		t.Errorf("finding = %+v", f)
	}
	tabs := "rules:\n  formatting: {options: {indent: tab}}\n"
	if _, got := checktest.Findings(t, "formatting", "f() {\n\techo hi\n}\n", tabs); got != "" {
		t.Errorf("tabs: %q", got)
	}
	fs, got := checktest.Findings(t, "formatting", "f() {\n  a\n  b\n}\n", tabs)
	if got != "2:f" || !strings.HasSuffix(fs[0].Message, "(2 lines differ from here): run shfmt -w a.sh") {
		t.Errorf("spaces in tab mode: %q %+v", got, fs)
	}
	if _, err := check.Resolve(checktest.Config(t, "rules:\n  formatting: {options: {indent: x}}\n")); err == nil {
		t.Errorf("invalid option: want a configuration error")
	}
}
