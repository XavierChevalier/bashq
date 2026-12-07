package check_test

// An external test package: the rules these tests configure are in
// packages rules/<rule>, which import check.
import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
	_ "github.com/XavierChevalier/bashq/rules" // every rule, for the catalog
)

func TestRuleSettings(t *testing.T) {
	cfg := checktest.Config(t, "rules:\n  cyclomatic-complexity: {enabled: true, max: 3}\n  function-length: {enabled: false}\n")
	s, err := check.Resolve(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Enabled("cyclomatic-complexity") || s.Max("cyclomatic-complexity") != 3 || s.Enabled("function-length") {
		t.Errorf("settings not applied")
	}
	if !s.Enabled("SC2086") {
		t.Errorf("ShellCheck codes follow the shellcheck rule")
	}

	for _, bad := range []string{
		"rules:\n  cognitive: {max: 3}\n",
		"rules:\n  duplication: {max: 3}\n",
		"rules:\n  nesting-depth: {max: -1}\n",
	} {
		if _, err := check.Resolve(checktest.Config(t, bad)); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
	if err := s.Only([]string{"function-length", "SC2086"}); err != nil {
		t.Fatal(err)
	}
	if !s.Enabled("function-length") || s.Enabled("cognitive-complexity") || !s.Enabled("parse-error") || !s.Enabled("SC1000") {
		t.Errorf("Only: wrong rules enabled")
	}
}

func TestRuleOptions(t *testing.T) {
	s, err := check.Resolve(checktest.Config(t, "rules:\n  bash-version: {options: {target: \"4.4\"}}\n"))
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
		if _, err := check.Resolve(checktest.Config(t, bad)); err == nil || !strings.Contains(err.Error(), "has no option") {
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
		if _, err := check.Resolve(checktest.Config(t, bad)); err == nil || !strings.Contains(err.Error(), "option") {
			t.Errorf("%q: err = %v, want a bad option value", bad, err)
		}
	}
	for _, good := range []string{
		"rules:\n  formatting: {options: {indent: tab}}\n",
		"rules:\n  indentation: {options: {indent: \"4\"}}\n",
		"rules:\n  bash-version: {options: {target: \"5.1\"}}\n",
	} {
		if _, err := check.Resolve(checktest.Config(t, good)); err != nil {
			t.Errorf("%q: err = %v", good, err)
		}
	}
}
