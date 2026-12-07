package unboundedloop

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestUnboundedLoop(t *testing.T) {
	fs, got := checktest.Findings(t, "unbounded-loop", "f() {\n  while true; do\n    poll || break\n  done\n}\nwhile :; do f; done\n", "")
	if got != "2:f 6:(top level)" {
		t.Fatalf("findings = %s", got)
	}
	f := fs[0]
	if f.Line != 2 || f.Col != 3 || f.Value != 1 || f.Severity != "warning" ||
		f.Message != "loop with no upper bound: bound it (a max count or a deadline) or assert one inside" {
		t.Errorf("finding = %+v", f)
	}
	if _, err := check.Resolve(checktest.Config(t, "rules:\n  unbounded-loop: {max: 3}\n")); err == nil {
		t.Errorf("unbounded-loop has no max: want an error")
	}
}
