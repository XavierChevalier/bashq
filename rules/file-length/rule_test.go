package filelength

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFileLength(t *testing.T) {
	script := strings.Repeat("echo x\n", 11)
	fs, got := checktest.Findings(t, "file-length", script, "rules:\n  file-length: {max: 10}\n")
	if got != "1:" || fs[0].Value != 11 || fs[0].Max != 10 || fs[0].Message != "file is 11 lines long (max 10)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := checktest.Findings(t, "file-length", script, "rules:\n  file-length: {max: 11}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
}
