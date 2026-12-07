package functionsperfile

import (
	"fmt"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionsPerFile(t *testing.T) {
	var many strings.Builder
	for i := range 31 {
		fmt.Fprintf(&many, "f%d() { :; }\n", i)
	}
	fs, got := checktest.Findings(t, "functions-per-file", many.String(), "")
	if got != "1:" || fs[0].Value != 31 || fs[0].Message != "file defines 31 functions (max 30)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := checktest.Findings(t, "functions-per-file", many.String(), "rules:\n  functions-per-file: {max: 31}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
}
