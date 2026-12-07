package cyclomaticcomplexity

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestCyclomaticComplexity(t *testing.T) {
	script := "for f in *; do\n  if [[ -f $f ]]; then\n    if [[ -s $f ]]; then echo \"$f\"; fi\n  fi\ndone\n"
	if _, got := checktest.Findings(t, "cyclomatic-complexity", script, "rules:\n  cyclomatic-complexity: {enabled: true, max: 3}\n"); got != "1:(top level)" {
		t.Errorf("top level: findings = %q", got)
	}
	fs, got := checktest.Findings(t, "cyclomatic-complexity", "f() {\n"+script+"}\n", "rules:\n  cyclomatic-complexity: {enabled: true, max: 3}\n")
	if got != "1:f" || fs[0].Value != 4 || fs[0].EndLine != 7 || fs[0].Message != "f has a cyclomatic complexity of 4 (max 3)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := checktest.Findings(t, "cyclomatic-complexity", script, "rules:\n  cyclomatic-complexity: {enabled: true, max: 4}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
}
