// Package checktest runs bashq's rules on scripts written by a test: the
// helpers of the tests of rules/<rule>/.
package checktest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/config"
)

// Project writes files (path → content) in a new directory and makes it
// the current directory of the test.
func Project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	return dir
}

// Config loads a configuration written in YAML.
func Config(t *testing.T, yaml string) *config.Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), config.FileName)
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// Findings runs only rule on one script, a.sh, with an optional
// configuration, and returns its findings and "line:function" for each,
// space-separated.
func Findings(t *testing.T, rule, script, yaml string) ([]check.Finding, string) {
	t.Helper()
	fs, _ := run(t, rule, map[string]string{"a.sh": script}, []string{"a.sh"}, yaml)
	var parts []string
	for _, f := range fs {
		parts = append(parts, fmt.Sprintf("%d:%s", f.Line, f.Function))
	}
	return fs, strings.Join(parts, " ")
}

// ProjectFindings runs only rule on several scripts and returns its
// findings and "path:line:function" for each, space-separated.
func ProjectFindings(t *testing.T, rule string, files map[string]string, yaml string) ([]check.Finding, string) {
	t.Helper()
	fs, _ := run(t, rule, files, []string{"."}, yaml)
	var parts []string
	for _, f := range fs {
		parts = append(parts, fmt.Sprintf("%s:%d:%s", f.Path, f.Line, f.Function))
	}
	return fs, strings.Join(parts, " ")
}

// FileModeFindings writes one script with a file mode, runs only rule on
// it and returns its findings as "line:function:message", space-separated.
func FileModeFindings(t *testing.T, rule, name, content string, mode os.FileMode) string {
	t.Helper()
	Project(t, map[string]string{name: content})
	if err := os.Chmod(name, mode); err != nil {
		t.Fatal(err)
	}
	r, err := check.Run(check.Options{Config: Config(t, "shellcheck: {enabled: never}\n"), Paths: []string{name}, Only: []string{rule}})
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, f := range r.New {
		parts = append(parts, fmt.Sprintf("%d:%s:%s", f.Line, f.Function, f.Message))
	}
	return strings.Join(parts, " ")
}

func run(t *testing.T, rule string, files map[string]string, paths []string, yaml string) ([]check.Finding, *check.Report) {
	t.Helper()
	Project(t, files)
	cfg := Config(t, yaml+"shellcheck: {enabled: never}\n")
	r, err := check.Run(check.Options{Config: cfg, Paths: paths, Only: []string{rule}})
	if err != nil {
		t.Fatal(err)
	}
	var out []check.Finding
	for _, f := range r.New {
		if f.Rule != rule {
			t.Errorf("%s: unexpected %s finding: %s", rule, f.Rule, f.Message)
			continue
		}
		out = append(out, f)
	}
	return out, r
}

// Case is a script and the findings expected on it, "line:function …",
// "" for none. An alias of an unnamed struct, so that a table of cases can
// list its fields without their names: {"name", "script", "want"}.
type Case = struct {
	Name   string
	Script string
	Want   string
}

// Cases runs rule on each case and checks its findings.
func Cases(t *testing.T, rule, yaml string, cases []Case) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			if _, got := Findings(t, rule, tc.Script, yaml); got != tc.Want {
				t.Errorf("%s findings = %q, want %q\n%s", rule, got, tc.Want, tc.Script)
			}
		})
	}
}
