package looprunsonce

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestLoopRunsOnce(t *testing.T) {
	checktest.Cases(t, "loop-runs-once", "", []checktest.Case{
		{"break at the end", "for f in *.log; do\n  echo \"$f\"\n  break\ndone\n", "1:(top level)"},
		{"return and exit", "f() {\n  while read -r l; do\n    echo \"$l\"\n    return 0\n  done\n}\nuntil a; do exit 1; done\n", "2:f 7:(top level)"},
		{"break in a branch", "for f in *; do\n  if [[ -f $f ]]; then break; fi\ndone\n", ""},
		{"continue can skip the break", "for f in *; do\n  [[ -f $f ]] || continue\n  echo \"$f\"\n  break\ndone\n", ""},
		{"no jump", "for f in *; do echo \"$f\"; done\n", ""},
	})
	fs, _ := checktest.Findings(t, "loop-runs-once", "for f in *; do echo; break; done\n", "")
	if f := fs[0]; f.Message != "loop always stops in its first iteration: remove the loop, or the break at its end" {
		t.Errorf("finding = %+v", f)
	}
}
