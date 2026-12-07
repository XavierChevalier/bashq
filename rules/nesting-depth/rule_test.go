package nestingdepth

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestNestingDepth(t *testing.T) {
	deep := "if a; then\n  if b; then\n    if c; then\n      if d; then\n        if e; then\n          :\n        fi\n      fi\n    fi\n  fi\nfi\n"
	fs, got := checktest.Findings(t, "nesting-depth", deep, "")
	if got != "5:(top level)" || fs[0].Value != 5 || fs[0].Max != 4 || fs[0].Message != "(top level) nests control structures 5 deep (max 4)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	checktest.Cases(t, "nesting-depth", "", []checktest.Case{
		{"in a function", "f() {\n" + deep + "}\n", "6:f"},
		{"four is the max", "if a; then\n  if b; then\n    if c; then\n      if d; then :; fi\n    fi\n  fi\nfi\n", ""},
	})
}
