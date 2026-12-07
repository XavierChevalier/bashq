package check_test

// An external test package: the rules these tests turn off are in packages
// rules/<rule>, which import check.
import (
	"strconv"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
	_ "github.com/XavierChevalier/bashq/rules/function-length"
	_ "github.com/XavierChevalier/bashq/rules/hardcoded-ip"
	_ "github.com/XavierChevalier/bashq/rules/magic-number"
	_ "github.com/XavierChevalier/bashq/rules/todo-comment"
)

// ruleLines lists "rule@line" of findings, for short assertions.
func ruleLines(findings []check.Finding) string {
	var parts []string
	for _, f := range findings {
		parts = append(parts, f.Rule+"@"+strconv.Itoa(f.Line))
	}
	return strings.Join(parts, " ")
}

func runDirectives(t *testing.T, script string, ratchet bool) *check.Report {
	t.Helper()
	checktest.Project(t, map[string]string{"a.sh": script})
	cfg := checktest.Config(t, "rules:\n  magic-number:\n    enabled: true\n")
	r, err := check.Run(check.Options{Config: cfg, Paths: []string{"a.sh"}, Only: []string{"magic-number", "todo-comment", "function-length"}, Ratchet: ratchet})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDirectives(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   string // rule@line of what is still reported
	}{
		{"next line turns off its rule on the next line only",
			"# bashq-disable-next-line magic-number -- seconds per day\n(( x = y * 86400 ))\n(( x = y * 3600 ))\n",
			"magic-number@3"},
		{"same line",
			"(( x = y * 86400 )) # bashq-disable-line magic-number -- seconds per day\n",
			""},
		{"another rule is still reported",
			"# bashq-disable-next-line todo-comment -- tracked in #12\n(( x = y * 86400 ))\n",
			"disable-directive@1 magic-number@2"},
		{"a block runs until its enable",
			"(( a = b * 7 ))\n# bashq-disable magic-number -- units\n(( x = y * 86400 ))\n(( x = y * 3600 ))\n# bashq-enable magic-number\n(( x = y * 60 ))\n",
			"magic-number@1 magic-number@6"},
		{"a block in the header covers the whole file",
			"#!/bin/bash\n# bashq-disable magic-number -- units\n(( x = y * 86400 ))\n",
			""},
		{"no reason is a finding and turns off nothing",
			"# bashq-disable-next-line magic-number\n(( x = y * 86400 ))\n",
			"disable-directive@1 magic-number@2"},
		{"an empty reason is no reason",
			"# bashq-disable-next-line magic-number --\n(( x = y * 86400 ))\n",
			"disable-directive@1 magic-number@2"},
		{"no rule is a finding",
			"# bashq-disable-next-line -- why\n(( x = y * 86400 ))\n",
			"disable-directive@1 magic-number@2"},
		{"an unknown rule is a finding",
			"# bashq-disable-next-line magic-numbers -- why\n(( x = y * 86400 ))\n",
			"disable-directive@1 magic-number@2"},
		{"several rules",
			"# bashq-disable-next-line magic-number, todo-comment -- why\n(( x = y * 86400 )) # TODO later\n",
			""},
		{"a directive that turns off nothing is a finding",
			"# bashq-disable-next-line magic-number -- why\n(( x = y + 1 ))\n",
			"disable-directive@1"},
		{"a rule that does not run makes no unused finding",
			"# bashq-disable-next-line hardcoded-ip -- why\n(( x = y + 1 ))\n",
			""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := runDirectives(t, tt.script, true)
			if got := ruleLines(r.New); got != tt.want {
				t.Errorf("reported %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDirectiveCountsAndRatchet(t *testing.T) {
	r := runDirectives(t, "# bashq-disable-next-line magic-number -- seconds per day\n(( x = y * 86400 ))\n", true)
	if r.Disabled != 1 || len(r.New) != 0 {
		t.Errorf("disabled = %d, new = %s", r.Disabled, ruleLines(r.New))
	}
	// Without the ratchet, an unused directive is not reported (as a stale
	// baseline row is not).
	r = runDirectives(t, "# bashq-disable-next-line magic-number -- why\n(( x = y + 1 ))\n", false)
	if len(r.New) != 0 {
		t.Errorf("without ratchet: %s", ruleLines(r.New))
	}
}

func TestDirectiveOnAFunction(t *testing.T) {
	body := strings.Repeat("  echo x\n", 72)
	// The function's comment, then the directive: the comment still counts.
	script := "# Prints x.\n# bashq-disable-next-line function-length -- one echo per line, on purpose\nf() {\n" + body + "}\n"
	r := runDirectives(t, script, true)
	if len(r.New) != 0 || r.Disabled != 1 {
		t.Errorf("new = %s, disabled = %d", ruleLines(r.New), r.Disabled)
	}
}

func TestDirectiveOnARuleNoCommentTurnsOff(t *testing.T) {
	for _, rule := range []string{"disable-directive", "parse-error", "baseline-stale"} {
		t.Run(rule, func(t *testing.T) {
			r := runDirectives(t, "# bashq-disable-next-line "+rule+" -- why\nif true; then\n", true)
			if got := ruleLines(r.New); got != "disable-directive@1 parse-error@2" {
				t.Fatalf("reported %q", got)
			}
			want := "bashq-disable-next-line turns off " + rule + ", which no comment can turn off: remove it"
			if r.New[0].Message != want {
				t.Errorf("message %q, want %q", r.New[0].Message, want)
			}
		})
	}
}

func TestDirectivesAreNotBaselined(t *testing.T) {
	r := runDirectives(t, "# bashq-disable-next-line magic-number\n(( x = y * 86400 ))\n", true)
	b := check.NewBaseline(r.All)
	for k := range b {
		if k.Rule == "disable-directive" {
			t.Errorf("baseline holds %v", k)
		}
	}
}
