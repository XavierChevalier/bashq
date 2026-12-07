package embeddedprogramlength

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

// complexityAwk returns an awk call whose program spans n lines.
func complexityAwk(n int) string {
	return "f() {\n  awk '\n" + strings.Repeat("    { print }\n", n-2) + "  ' file\n}\n"
}

func TestEmbeddedProgramLength(t *testing.T) {
	fs, got := checktest.Findings(t, "embedded-program-length", complexityAwk(21), "")
	if got != "2:f" || fs[0].Value != 21 || fs[0].Message != "awk program is 21 lines long: move it to a file of its own (max 20)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	body := strings.Repeat("x\n", 20)
	checktest.Cases(t, "embedded-program-length", "", []checktest.Case{
		{"twenty is the max", complexityAwk(20), ""},
		{"awk with options", "awk -F: -v n=1 '\n" + body + "' /etc/passwd\n", "1:(top level)"},
		{"awk -f reads a file", "awk -f prog.awk '\n" + body + "'\n", ""},
		{"sed -e", "sed -n -e '\n" + body + "' file\n", "1:(top level)"},
		{"jq with --arg", "jq --arg k v '\n" + body + "' in.json\n", "1:(top level)"},
		{"python -c", "python3 -c '\n" + body + "'\n", "1:(top level)"},
		{"perl -E", "sudo perl -E '\n" + body + "'\n", "1:(top level)"},
		{"python running a file", "python3 tool.py '\n" + body + "'\n", ""},
		{"python reading a heredoc", "python3 - <<'EOF'\n" + body + "x\nEOF\n", "1:(top level)"},
		{"node reading a heredoc", "node <<EOF\n" + body + "x\nEOF\n", "1:(top level)"},
		{"heredoc at the max", "python3 -u - <<EOF\n" + body + "EOF\n", ""},
		{"cat of a heredoc is text", "cat <<EOF\n" + body + body + "EOF\n", ""},
		{"short heredoc", "python3 <<EOF\nprint(1)\nEOF\n", ""},
	})
}
