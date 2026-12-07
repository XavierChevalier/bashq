package indentation

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestIndentation(t *testing.T) {
	checktest.Cases(t, "indentation", "", []checktest.Case{
		{"three spaces", "f() {\n   echo hi\n}\n", "2:f"},
		{"two and four spaces", "f() {\n  if a; then\n    b\n  fi\n}\n", ""},
		{"tab in space mode", "f() {\n\techo hi\n}\n", "2:f"},
		{"one finding per function", "f() {\n   a\n   b\n}\ng() {\n echo\n}\n", "2:f 6:g"},
		{"top level", "if a; then\n b\nfi\n", "2:(top level)"},
		{"heredoc body is data", "cat <<EOF\n   x\nEOF\n", ""},
		{"multi-line string is data", "echo \"a\n   b\"\n", ""},
		{"continuation is aligned", "cmd --a \\\n     --b\nx |\n   y\na &&\n   b\na ||\n   b\n", ""},
		{"blank lines", "f() {\n\n   \n  :\n}\n", ""},
	})
	fs, _ := checktest.Findings(t, "indentation", "f() {\n   a\n   b\n}\n", "")
	if f := fs[0]; f.Value != 2 || f.Col != 1 || f.Message != "2 lines are not indented with 2 spaces" {
		t.Errorf("finding = %+v", f)
	}
	tabs := "rules:\n  indentation: {options: {indent: tab}}\n"
	if _, got := checktest.Findings(t, "indentation", "f() {\n\tif a; then\n\t\tb\n\tfi\n}\n", tabs); got != "" {
		t.Errorf("tabs: %q", got)
	}
	fs, got := checktest.Findings(t, "indentation", "f() {\n  echo\n}\n", tabs)
	if got != "2:f" || fs[0].Message != "1 line is not indented with tabs" {
		t.Errorf("spaces in tab mode: %q %+v", got, fs)
	}
	if _, got := checktest.Findings(t, "indentation", "f() {\n  echo\n}\n", "rules:\n  indentation: {options: {indent: \"4\"}}\n"); got != "2:f" {
		t.Errorf("4 spaces: %q", got)
	}
	if _, got := checktest.Findings(t, "indentation", "f() {\n   echo\n}\n", "rules:\n  indentation: {options: {indent: \"0\"}}\n"); got != "2:f" {
		t.Errorf("0 means tabs: %q", got)
	}
	if _, err := check.Resolve(checktest.Config(t, "rules:\n  indentation: {options: {indent: wide}}\n")); err == nil {
		t.Errorf("invalid option: want a configuration error")
	}
}
