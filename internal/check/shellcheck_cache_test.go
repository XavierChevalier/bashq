package check

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

// loggedShellCheck makes a fake shellcheck that finds SC2086 on line 1 of
// each script, and returns a function that runs bashq with a cache and lists
// the scripts ShellCheck read.
func loggedShellCheck(t *testing.T) (run func() string, cache string) {
	t.Helper()
	dir := t.TempDir()
	fake, log := filepath.Join(dir, "shellcheck"), filepath.Join(dir, "log")
	cache = filepath.Join(dir, "cache")
	if err := os.WriteFile(fake, []byte(`#!/bin/sh
[ "$1" = --version ] && { echo "version: 1"; exit; }
for last; do :; done
echo "$last" >>`+log+`
printf '{"comments":[{"file":"%s","line":1,"endLine":1,"column":1,"endColumn":2,"level":"warning","code":2086,"message":"m"}]}' "$last"
exit 1
`), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := cfgWith(t, "shellcheck: {enabled: always, path: "+fake+"}\n")
	return func() string {
		t.Helper()
		os.Remove(log)
		r, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{"shellcheck"}, ShellCheckCache: cache})
		if err != nil {
			t.Fatal(err)
		}
		if len(r.New) != len(r.Analysis.Files) {
			t.Errorf("%d findings on %d files: %+v", len(r.New), len(r.Analysis.Files), r.New)
		}
		for _, f := range r.New {
			if r.Analysis.File(f.Path) == nil && !strings.HasSuffix(f.Path, ".yml") {
				t.Errorf("a finding on %q", f.Path)
			}
		}
		data, _ := os.ReadFile(log)
		read := strings.Fields(string(data))
		sort.Strings(read)
		return strings.Join(read, " ")
	}, cache
}

func TestShellCheckReadsAgainOnlyWhatMayHaveChanged(t *testing.T) {
	project(t, map[string]string{
		"alone.sh":      "echo a\n",
		"main.sh":       "source \"${dir}/lib/log.sh\"\n",
		"directive.sh":  "# shellcheck source=lib/log.sh\nsource \"$1\"\n",
		"lib/log.sh":    ". \"$(dirname \"$0\")/color.sh\"\n",
		"lib/color.sh":  "red=1\n",
		"outside.sh":    "source ./settings.env\n",
		"lib/anchor.sh": "# shellcheck source-path=SCRIPTDIR/../etc\nsource anchor.conf\n",
	})
	write := func(path, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run, _ := loggedShellCheck(t)
	const all = "alone.sh directive.sh lib/anchor.sh lib/color.sh lib/log.sh main.sh outside.sh"
	for _, step := range []struct {
		name   string
		change func()
		read   string
	}{
		{"the first run", func() {}, all},
		{"nothing changed", func() {}, ""},
		{"a script nobody sources", func() { write("alone.sh", "echo b\n") }, "alone.sh"},
		{"a file sourced through another", func() { write("lib/color.sh", "red=2\n") }, "directive.sh lib/color.sh lib/log.sh main.sh"},
		{"a sourced file that is no script appears", func() { write("settings.env", "a=1\n") }, "outside.sh"},
		{"and changes", func() { write("settings.env", "a=2\n") }, "outside.sh"},
		{"a file on the source-path appears", func() { write("etc/anchor.conf", "a=1\n") }, "lib/anchor.sh"},
		{"a .shellcheckrc of one directory", func() { write("lib/.shellcheckrc", "disable=SC2034\n") }, "lib/anchor.sh lib/color.sh lib/log.sh"},
		{"back to a text already read", func() { write("alone.sh", "echo a\n") }, ""},
	} {
		step.change()
		if got := run(); got != step.read {
			t.Errorf("%s: ShellCheck read %q, want %q", step.name, got, step.read)
		}
	}
}

func TestShellCheckCacheSurvivesADamagedEntryAndDropsOldOnes(t *testing.T) {
	project(t, map[string]string{"a.sh": "echo a\n"})
	run, cache := loggedShellCheck(t)
	run()
	entries, _ := filepath.Glob(filepath.Join(cache, "*.json"))
	if len(entries) != 1 {
		t.Fatalf("entries = %v", entries)
	}
	if err := os.WriteFile(entries[0], []byte("[{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := run(); got != "a.sh" {
		t.Errorf("a damaged entry: ShellCheck read %q", got)
	}

	long := time.Now().Add(-2 * shellCheckCacheAge)
	stale := filepath.Join(cache, "stale.json")
	if err := os.WriteFile(stale, []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{stale, entries[0], filepath.Join(cache, "trimmed")} {
		if err := os.Chtimes(p, long, long); err != nil {
			t.Fatal(err)
		}
	}
	if got := run(); got != "" { // reading an entry makes it young again
		t.Errorf("an old entry: ShellCheck read %q", got)
	}
	if left, _ := filepath.Glob(filepath.Join(cache, "*.json")); len(left) != 1 || left[0] != entries[0] {
		t.Errorf("entries left = %v", left)
	}
}

func TestShellCheckCachesEmbeddedShell(t *testing.T) {
	project(t, map[string]string{".github/workflows/ci.yml": "on: push\njobs:\n  t:\n    steps:\n      - run: echo $1\n"})
	run, _ := loggedShellCheck(t)
	if got := run(); !strings.HasSuffix(got, "0.sh") {
		t.Errorf("the first run read %q", got)
	}
	if got := run(); got != "" {
		t.Errorf("the second run read %q", got)
	}
}
