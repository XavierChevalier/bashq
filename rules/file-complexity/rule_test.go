package filecomplexity

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

// complex is a function of cognitive complexity 6.
const complex = `f() {
  local a
  for a in "$@"; do
    if [[ -n $a ]]; then
      while b; do c; done
    fi
  done
}
`

func TestFileComplexity(t *testing.T) {
	// complex is a function of cognitive complexity 6; the top level adds 1.
	script := complex + "if a; then b; fi\n"
	fs, got := checktest.Findings(t, "file-complexity", script, "rules:\n  file-complexity: {max: 6}\n")
	if got != "1:" || fs[0].Value != 7 || fs[0].Message != "file has a cognitive complexity of 7 in total: split it into libraries (max 6)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := checktest.Findings(t, "file-complexity", script, "rules:\n  file-complexity: {max: 7}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
	if _, got := checktest.Findings(t, "file-complexity", script, ""); got != "" {
		t.Errorf("default max 200: %q", got)
	}
}
