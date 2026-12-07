package cognitivecomplexity

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestCognitiveComplexity(t *testing.T) {
	script := "f() {\n  for a in \"$@\"; do\n    if [[ -n $a ]]; then\n      while b; do c; done\n    fi\n  done\n}\n"
	fs, got := checktest.Findings(t, "cognitive-complexity", script, "rules:\n  cognitive-complexity: {max: 5}\n")
	if got != "1:f" || fs[0].Value != 6 || fs[0].Max != 5 || fs[0].EndLine != 7 || fs[0].Message != "f has a cognitive complexity of 6 (max 5)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := checktest.Findings(t, "cognitive-complexity", script, "rules:\n  cognitive-complexity: {max: 6}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
}

func TestTopLevelComplexity(t *testing.T) {
	script := "for f in *; do\n  if [[ -f $f ]]; then\n    if [[ -s $f ]]; then echo \"$f\"; fi\n  fi\ndone\n"
	fs, got := checktest.Findings(t, "cognitive-complexity", script, "rules:\n  cognitive-complexity: {max: 5}\n")
	if got != "1:(top level)" || fs[0].Value != 6 || fs[0].EndLine != 0 || fs[0].Message != "(top level) has a cognitive complexity of 6 (max 5)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	// The line is the first structure that costs something.
	if _, got := checktest.Findings(t, "cognitive-complexity", "echo start\n"+script, "rules:\n  cognitive-complexity: {max: 5}\n"); got != "2:(top level)" {
		t.Errorf("findings = %q, want the line of the first increment", got)
	}
}
