package linelength

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestLineLength(t *testing.T) {
	wide := "  echo " + strings.Repeat("x", 30)
	script := "# Long lines.\nf() {\n" + wide + "\n" + wide + "x\n}\n" + wide + "\n"
	fs, got := checktest.Findings(t, "line-length", script, "rules:\n  line-length: {max: 36}\n")
	if got != "3:f 4:f 6:(top level)" {
		t.Fatalf("findings = %s", got)
	}
	f := fs[1]
	if f.Line != 4 || f.Col != 37 || f.Value != 38 || f.Max != 36 || f.Message != "line is 38 characters long (max 36)" {
		t.Errorf("finding = %+v", f)
	}

	// The baseline counts the long lines of a function: one more fails,
	// even a shorter one; one fewer is stale.
	b := check.NewBaseline(fs)
	if got := b[check.Key{Rule: "line-length", Path: "a.sh", Function: "f"}]; got != 2 {
		t.Errorf("baseline row = %d, want 2 lines", got)
	}
	s, _ := check.Resolve(checktest.Config(t, "rules:\n  line-length: {max: 36}\n"))
	analysed := map[string]bool{"a.sh": true}
	if out := b.Apply(append(fs, fs[0]), s, analysed, true); len(out.New) != 3 {
		t.Errorf("a third long line in f: want its 3 lines reported, got %+v", out.New)
	}
	if out := b.Apply(fs[1:], s, analysed, true); len(out.New) != 1 || out.New[0].Rule != "baseline-stale" || out.New[0].Function != "f" {
		t.Errorf("one line fixed: want a stale row, got %+v", out.New)
	}

	if _, got := checktest.Findings(t, "line-length", script, "rules:\n  line-length: {max: 38}\n"); got != "" {
		t.Errorf("at the max: findings = %s, want none", got)
	}
}
