package functionlength

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionLength(t *testing.T) {
	long := "f() {\n" + strings.Repeat("  echo x\n", 69) + "}\n"
	fs, got := checktest.Findings(t, "function-length", long, "")
	if got != "1:f" || fs[0].Value != 71 || fs[0].EndLine != 71 || fs[0].Message != "f is 71 lines long (max 70)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := checktest.Findings(t, "function-length", long, "rules:\n  function-length: {max: 71}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
	// The top level has no function-length: file-length covers it.
	if _, got := checktest.Findings(t, "function-length", strings.Repeat("echo x\n", 100), ""); got != "" {
		t.Errorf("function-length on the top level: %q", got)
	}
}
