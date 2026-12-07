package rules

import (
	"os"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
)

// TestEveryRulePackageIsImported checks that rules.go imports every folder
// that holds Go code, so that bashq runs the rule.
func TestEveryRulePackageIsImported(t *testing.T) {
	src, err := os.ReadFile("rules.go")
	if err != nil {
		t.Fatal(err)
	}
	dirs, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		if _, err := os.Stat(d.Name() + "/rule.go"); err != nil {
			continue
		}
		if !strings.Contains(string(src), `"github.com/XavierChevalier/bashq/rules/`+d.Name()+`"`) {
			t.Errorf("rules.go does not import rules/%s: bashq would not run it", d.Name())
		}
	}
}

func TestCatalogIsConsistent(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range check.Catalog {
		if seen[r.Name] {
			t.Errorf("%s: twice in the catalog", r.Name)
		}
		seen[r.Name] = true
		switch r.Severity {
		case "error", "warning", "note":
		default:
			t.Errorf("%s: severity %q", r.Name, r.Severity)
		}
		if r.Kind == check.Measure && r.DefaultMax == 0 {
			t.Errorf("%s: a measure rule needs a max", r.Name)
		}
	}
}

// TestEveryRuleIsDocumented keeps rules/ in step with the catalog: a
// folder per rule with its page, which SARIF and Sonar reports link every
// finding to, and a row in the index.
func TestEveryRuleIsDocumented(t *testing.T) {
	index, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range check.Catalog {
		page, err := os.ReadFile(r.Name + "/README.md")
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
	for _, r := range check.Catalog {
		if _, err := os.Stat(r.Name + "/proof.test.sh"); err != nil {
			t.Errorf("rule %s has no proof: write rules/%s/proof.test.sh", r.Name, r.Name)
		}
	}
}
