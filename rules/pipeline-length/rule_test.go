package pipelinelength

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestPipelineLength(t *testing.T) {
	fs, got := checktest.Findings(t, "pipeline-length", "f() {\n  cat log | grep x | sort | uniq -c | sort -rn | head\n}\n", "")
	if got != "2:f" || fs[0].Value != 6 || fs[0].Col != 3 || fs[0].Message != "pipeline has 6 stages: name the steps with functions, or do the work in one awk (max 5)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "pipeline-length", "", []checktest.Case{
		{"five is the max", "a | b | c | d | e\n", ""},
		{"over several lines, |& included", "a |\n  b |&\n  c |\n  d |\n  e |\n  f\n", "1:(top level)"},
		{"pipeline in a substitution counts alone", "x=$(a | b | c) | d | e | f | g\n", ""},
		{"lists are not pipes", "a && b && c && d && e && f\n", ""},
	})
}
