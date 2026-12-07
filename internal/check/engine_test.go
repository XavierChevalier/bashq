package check_test

// An external test package: the rules these tests run are in packages
// rules/<rule>, which import check.
import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
	_ "github.com/XavierChevalier/bashq/rules/cognitive-complexity"
	_ "github.com/XavierChevalier/bashq/rules/dynamic-code"
	_ "github.com/XavierChevalier/bashq/rules/missing-local"
	_ "github.com/XavierChevalier/bashq/rules/strict-mode"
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

// ruleNames lists "rule@path:function" of findings, for short assertions.
func ruleNames(findings []check.Finding) string {
	var parts []string
	for _, f := range findings {
		parts = append(parts, f.Rule+"@"+f.Path+":"+f.Function)
	}
	return strings.Join(parts, " ")
}

func TestThresholds(t *testing.T) {
	checktest.Project(t, map[string]string{"a.sh": complex})
	cfg := checktest.Config(t, "rules:\n  cognitive-complexity: {max: 5}\nshellcheck: {enabled: never}\n")
	r, err := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"cognitive-complexity"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := ruleNames(r.New); got != "cognitive-complexity@a.sh:f" {
		t.Fatalf("findings = %s", got)
	}
	f := r.New[0]
	if f.Value != 6 || f.Max != 5 || f.Line != 1 || f.Message != "f has a cognitive complexity of 6 (max 5)" {
		t.Errorf("finding = %+v", f)
	}

	cfg = checktest.Config(t, "rules:\n  cognitive-complexity: {max: 6}\nshellcheck: {enabled: never}\n")
	if r, _ := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"cognitive-complexity"}}); len(r.New) != 0 {
		t.Errorf("at the max: findings = %s, want none", ruleNames(r.New))
	}
}

func TestBaselineRatchet(t *testing.T) {
	dir := checktest.Project(t, map[string]string{"a.sh": complex, "b.sh": "g() { if a; then b; fi; }\n"})
	cfg := checktest.Config(t, "rules:\n  cognitive-complexity: {max: 1}\nshellcheck: {enabled: never}\n")
	baseline := filepath.Join(dir, "baseline.tsv")
	run := func() *check.Report {
		t.Helper()
		r, err := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"cognitive-complexity"}, Baseline: baseline, Ratchet: true})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	// Accept today's debt.
	var buf bytes.Buffer
	if err := check.NewBaseline(run().All).Write(&buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "cognitive-complexity\ta.sh\tf\t6\n") {
		t.Fatalf("baseline =\n%s", buf.String())
	}
	if err := os.WriteFile(baseline, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := run(); len(r.New) != 0 || r.Baselined != 1 {
		t.Fatalf("with baseline: new = %s, baselined = %d", ruleNames(r.New), r.Baselined)
	}

	// A new problem fails.
	os.WriteFile("b.sh", []byte("g() { if a; then if b; then c; fi; fi; }\n"), 0o644)
	if got := ruleNames(run().New); got != "cognitive-complexity@b.sh:g" {
		t.Errorf("new problem: findings = %s", got)
	}

	// A worse function fails, and says what the baseline allowed.
	os.WriteFile("b.sh", []byte("g() { :; }\n"), 0o644)
	os.WriteFile("a.sh", []byte(strings.Replace(complex, "c; done", "if c; then d; fi; done", 1)), 0o644)
	r := run()
	if got := ruleNames(r.New); got != "cognitive-complexity@a.sh:f" || r.New[0].Allowed != 6 || r.New[0].Value != 10 {
		t.Errorf("worse: findings = %s %+v", got, r.New)
	}

	// A better function makes its row stale: the baseline must shrink.
	os.WriteFile("a.sh", []byte("f() { if a; then if b; then c; fi; fi; }\n"), 0o644)
	r = run()
	if got := ruleNames(r.New); got != "baseline-stale@a.sh:f" || !strings.Contains(r.New[0].Message, "at 6, the code is now at 3") {
		t.Errorf("better: findings = %s %+v", got, r.New)
	}
	if r, _ := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"cognitive-complexity"}, Baseline: baseline}); len(r.New) != 0 {
		t.Errorf("without ratchet: findings = %s", ruleNames(r.New))
	}

	// A fixed function's row must go.
	os.WriteFile("a.sh", []byte("f() { :; }\n"), 0o644)
	if r := run(); len(r.New) != 1 || !strings.Contains(r.New[0].Message, "remove the row") {
		t.Errorf("fixed: findings = %+v", r.New)
	}

	// Rows of files not analysed are left alone.
	if r, _ := check.Run(check.Options{Config: cfg, Paths: []string{"b.sh"}, Only: []string{"cognitive-complexity"}, Baseline: baseline, Ratchet: true}); len(r.New) != 0 {
		t.Errorf("subset: findings = %s", ruleNames(r.New))
	}
}

func TestRuleExclude(t *testing.T) {
	var body strings.Builder
	for i := range 12 {
		body.WriteString("  step_" + string(rune('a'+i)) + " --flag\n")
	}
	dir := checktest.Project(t, map[string]string{
		"lib/a.sh":       complex,
		"oneshot/old.sh": "a() {\n" + body.String() + "}\n",
		"oneshot/new.sh": "b() {\n" + body.String() + "}\n" + complex,
	})
	cfg := checktest.Config(t, `
rules:
  cognitive-complexity: {max: 1, exclude: ["lib/*.sh"]}
  duplication: {exclude: [oneshot]}
duplication: {min-units: 10, min-lines: 10}
shellcheck: {enabled: never}
`)
	r, err := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"cognitive-complexity", "duplication"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := ruleNames(r.New); got != "cognitive-complexity@oneshot/new.sh:f" {
		t.Errorf("findings = %s: excluded paths must drop only their rule", got)
	}

	// A baseline row on an excluded path is not stale: the rule does not apply there.
	baseline := filepath.Join(dir, "b.tsv")
	os.WriteFile(baseline, []byte("cognitive-complexity\tlib/a.sh\tf\t6\ncognitive-complexity\toneshot/new.sh\tf\t6\n"), 0o644)
	r, _ = check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"cognitive-complexity", "duplication"}, Baseline: baseline, Ratchet: true})
	if len(r.New) != 0 {
		t.Errorf("findings = %s, want none", ruleNames(r.New))
	}
}

// TestNewRulesInTheBaseline checks that the new count rules work with a
// baseline like the others: tolerated per function, stale when fixed.
func TestNewRulesInTheBaseline(t *testing.T) {
	checktest.Project(t, map[string]string{"a.sh": "#!/bin/bash\nf() {\n  n=1\n  eval \"$x\"\n}\n"})
	cfg := checktest.Config(t, "shellcheck: {enabled: never}\n")
	r, err := check.Run(check.Options{Config: cfg, Paths: []string{"a.sh"}, Only: []string{"strict-mode", "missing-local", "dynamic-code"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := ruleNames(r.New); got != "strict-mode@a.sh: missing-local@a.sh:f dynamic-code@a.sh:f" {
		t.Fatalf("findings = %s", got)
	}
	b := check.NewBaseline(r.All)
	s, _ := check.Resolve(cfg)
	analysed := map[string]bool{"a.sh": true}
	if out := b.Apply(r.All, s, analysed, true); len(out.New) != 0 || out.Baselined != 3 {
		t.Errorf("baselined: %+v", out)
	}
	if out := b.Apply(r.All[1:], s, analysed, true); ruleNames(out.New) != "baseline-stale@a.sh:" {
		t.Errorf("strict mode fixed: %s", ruleNames(out.New))
	}
}
