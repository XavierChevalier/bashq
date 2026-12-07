package rules

import (
	"os"
	"strings"
	"testing"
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
