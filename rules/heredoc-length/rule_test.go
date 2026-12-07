package heredoclength

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestHeredocLength(t *testing.T) {
	fs, got := checktest.Findings(t, "heredoc-length", "f() {\n  cat <<EOF >conf\n"+strings.Repeat("key=value\n", 51)+"EOF\n}\n", "")
	if got != "2:f" || fs[0].Value != 51 || fs[0].Message != "heredoc is 51 lines long: move it to a template file (max 50)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	lines := strings.Repeat("text\n", 50)
	checktest.Cases(t, "heredoc-length", "", []checktest.Case{
		{"fifty is the max", "cat <<EOF\n" + lines + "EOF\n", ""},
		{"<<- with tabs", "cat <<-EOF\n" + strings.Repeat("\ttext\n", 51) + "\tEOF\n", "1:(top level)"},
		{"an interpreter's program is not a heredoc here", "python3 - <<EOF\n" + lines + "x\nEOF\n", ""},
		{"here-string", "cat <<< \"$big\"\n", ""},
		{"empty heredoc", "cat <<EOF\nEOF\n", ""},
	})
}
