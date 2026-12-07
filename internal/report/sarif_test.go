package report

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	_ "github.com/XavierChevalier/bashq/rules" // every rule, for the catalog
)

func TestSonarImpact(t *testing.T) {
	cases := map[string][3]string{
		"cognitive-complexity": {"FOCUSED", "MAINTAINABILITY", "MEDIUM"},
		"duplication":          {"DISTINCT", "MAINTAINABILITY", "MEDIUM"},
		"SC2086":               {"LOGICAL", "RELIABILITY", "MEDIUM"},
		"missing-local":        {"LOGICAL", "RELIABILITY", "MEDIUM"},
		"remote-code":          {"TRUSTWORTHY", "SECURITY", "HIGH"},
		"hardcoded-secret":     {"TRUSTWORTHY", "SECURITY", "HIGH"},
		"hardcoded-tmp":        {"TRUSTWORTHY", "SECURITY", "MEDIUM"},
		"todo-comment":         {"COMPLETE", "MAINTAINABILITY", "INFO"},
	}
	for id, want := range cases {
		a, q, s := sonarImpact(id)
		if [3]string{a, q, s} != want {
			t.Errorf("%s: %s %s %s, want %v", id, a, q, s, want)
		}
	}
	// Every rule of severity error is a HIGH impact.
	for _, r := range check.Catalog {
		if _, _, s := sonarImpact(r.Name); r.Severity == "error" && r.Name != "baseline-stale" && s != "HIGH" {
			t.Errorf("%s is an error but a %s impact", r.Name, s)
		}
	}
}
