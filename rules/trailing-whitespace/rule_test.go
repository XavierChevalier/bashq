package trailingwhitespace

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTrailingWhitespace(t *testing.T) {
	checktest.Cases(t, "trailing-whitespace", "", []checktest.Case{
		{"spaces", "echo hi  \n", "1:(top level)"},
		{"heredoc body is data", "cat <<EOF\nkeep these  \nEOF\n", ""},
		{"multi-line string is data", "echo \"a  \nb\"\n", ""},
		{"after the closing quote", "echo \"a\nb\"  \n", "2:(top level)"},
		{"single quotes", "echo 'a \nb'\n", ""},
		{"tabs", "f() {\n  echo hi\t\n}\n", "2:f"},
		{"dash heredoc body", "cat <<-EOF\n\tx \n\tEOF\n", ""},
		{"line after a heredoc", "cat <<EOF\nx\nEOF\necho  \n", "4:(top level)"},
		{"comment", "# note  \necho hi\n", "1:(top level)"},
		{"blank line of blanks", "echo a\n   \necho b\n", "2:(top level)"},
		{"crlf alone is no blank", "echo hi\r\n", ""},
	})
	fs, _ := checktest.Findings(t, "trailing-whitespace", "echo hi  \n", "")
	if f := fs[0]; f.Col != 8 || f.Message != "line ends with blanks: remove them" {
		t.Errorf("finding = %+v", f)
	}
}
