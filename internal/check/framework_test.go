package check

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestRuleOptions(t *testing.T) {
	s, err := Resolve(cfgWith(t, "rules:\n  bash-version: {options: {target: \"4.4\"}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Option("bash-version", "target"); got != "4.4" {
		t.Errorf("configured option = %q, want 4.4", got)
	}
	if got := s.Option("formatting", "indent"); got != "2" {
		t.Errorf("default option = %q, want 2", got)
	}
	for _, bad := range []string{
		"rules:\n  bash-version: {options: {targets: \"4\"}}\n",
		"rules:\n  file-length: {options: {x: \"1\"}}\n",
	} {
		if _, err := Resolve(cfgWith(t, bad)); err == nil || !strings.Contains(err.Error(), "has no option") {
			t.Errorf("%q: err = %v, want an unknown option", bad, err)
		}
	}
	// A bad value is an error too, not a rule silently turned off.
	for _, bad := range []string{
		"rules:\n  formatting: {options: {indent: \"wide\"}}\n",
		"rules:\n  indentation: {options: {indent: \"17\"}}\n",
		"rules:\n  bash-version: {options: {target: \"four\"}}\n",
		"rules:\n  bash-version: {options: {target: \"4\"}}\n",
	} {
		if _, err := Resolve(cfgWith(t, bad)); err == nil || !strings.Contains(err.Error(), "option") {
			t.Errorf("%q: err = %v, want a bad option value", bad, err)
		}
	}
	for _, good := range []string{
		"rules:\n  formatting: {options: {indent: tab}}\n",
		"rules:\n  indentation: {options: {indent: \"4\"}}\n",
		"rules:\n  bash-version: {options: {target: \"5.1\"}}\n",
	} {
		if _, err := Resolve(cfgWith(t, good)); err != nil {
			t.Errorf("%q: err = %v", good, err)
		}
	}
}

// projectFindingsOf runs only rule on several scripts and returns its
// findings as "path:line:function", space-separated.
func projectFindingsOf(t *testing.T, rule string, files map[string]string, yaml string) ([]Finding, string) {
	t.Helper()
	project(t, files)
	cfg := cfgWith(t, yaml+"shellcheck: {enabled: never}\n")
	r, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{rule}})
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	var out []Finding
	for _, f := range r.New {
		if f.Rule != rule {
			t.Errorf("%s: unexpected %s finding: %s", rule, f.Rule, f.Message)
			continue
		}
		out = append(out, f)
		parts = append(parts, fmt.Sprintf("%s:%d:%s", f.Path, f.Line, f.Function))
	}
	return out, strings.Join(parts, " ")
}

// TestEveryRuleIsDocumented keeps rules/ in step with the catalog: a
// folder per rule with its page, which SARIF and Sonar reports link every
// finding to, and a row in the index.
func TestEveryRuleIsDocumented(t *testing.T) {
	index, err := os.ReadFile("../../rules/README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range Catalog {
		page, err := os.ReadFile("../../rules/" + r.Name + "/README.md")
		if err != nil {
			t.Errorf("rule %s has no page: write rules/%s/README.md", r.Name, r.Name)
			continue
		}
		for _, want := range []string{"\n# " + r.Name + "\n", "\n## Why is this an issue?\n", "\n## How to fix it\n"} {
			if !strings.Contains(string(page), want) {
				t.Errorf("rules/%s/README.md has no %q", r.Name, strings.TrimSpace(want))
			}
		}
		if !strings.Contains(string(index), "| [`"+r.Name+"`]("+r.Name+"/README.md) |") {
			t.Errorf("rules/README.md has no row for %s in its table", r.Name)
		}
	}
}

// TestEveryRuleIsProved checks that each rule has its proof, a bashx test
// file that runs the code the rule reports (rules/README.md).
func TestEveryRuleIsProved(t *testing.T) {
	for _, r := range Catalog {
		if _, err := os.Stat("../../rules/" + r.Name + "/proof.test.sh"); err != nil {
			t.Errorf("rule %s has no proof: write rules/%s/proof.test.sh", r.Name, r.Name)
		}
	}
}
