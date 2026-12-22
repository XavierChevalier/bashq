package check

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/config"
)

func project(t *testing.T, files map[string]string) string {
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

func cfgWith(t *testing.T, yaml string) *config.Config {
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

func rules(findings []Finding) string {
	var parts []string
	for _, f := range findings {
		parts = append(parts, f.Rule+"@"+f.Path+":"+f.Function)
	}
	return strings.Join(parts, " ")
}

func TestParseErrorsAreFindings(t *testing.T) {
	project(t, map[string]string{"bad.sh": "f() {\n  if a; then\n}\n", "good.sh": "echo ok\n"})
	r, err := Run(Options{Config: cfgWith(t, "shellcheck: {enabled: never}\n"), Paths: []string{"."}, Only: []string{"parse-error"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.New) != 1 || r.New[0].Rule != "parse-error" || r.New[0].Path != "bad.sh" || r.New[0].Line == 0 {
		t.Fatalf("findings = %+v", r.New)
	}
	if len(r.Analysis.Files) != 1 {
		t.Errorf("the good file must still be measured")
	}
}

func TestDuplicationFinding(t *testing.T) {
	var body strings.Builder
	for i := range 12 {
		body.WriteString("  step_" + string(rune('a'+i)) + " --flag\n")
	}
	project(t, map[string]string{
		"a.sh": "a() {\n" + body.String() + "}\n",
		"b.sh": "b() {\n" + body.String() + "}\n",
	})
	cfg := cfgWith(t, "duplication: {min-units: 10, min-lines: 10}\nshellcheck: {enabled: never}\n")
	r, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{"duplication"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules(r.New); got != "duplication@b.sh:b" {
		t.Fatalf("findings = %s", got)
	}
	if r.New[0].Related == nil || r.New[0].Related.Path != "a.sh" {
		t.Errorf("related = %+v", r.New[0].Related)
	}

	cfg = cfgWith(t, "rules:\n  duplication: {enabled: false}\nshellcheck: {enabled: never}\n")
	r, _ = Run(Options{Config: cfg, Paths: []string{"."}})
	for _, f := range r.New {
		if f.Rule == "duplication" {
			t.Errorf("duplication disabled: %s", rules(r.New))
		}
	}
	if len(r.Analysis.Blocks) != 0 {
		t.Errorf("duplication disabled: blocks = %d, want none searched", len(r.Analysis.Blocks))
	}
}

func TestCountRulesInTheBaseline(t *testing.T) {
	b := Baseline{{Rule: "SC2086", Path: "a.sh", Function: "f"}: 2}
	s, _ := Resolve(config.Default())
	analysed := map[string]bool{"a.sh": true}
	f := Finding{Rule: "SC2086", Location: Location{Path: "a.sh", Line: 3}, Function: "f", Value: 1}

	if out := b.Apply([]Finding{f, f}, s, analysed, true); len(out.New) != 0 || out.Baselined != 2 {
		t.Errorf("two tolerated: %+v", out)
	}
	if out := b.Apply([]Finding{f, f, f}, s, analysed, true); len(out.New) != 3 {
		t.Errorf("three: all reported, got %+v", out)
	}
	if out := b.Apply([]Finding{f}, s, analysed, true); len(out.New) != 1 || out.New[0].Rule != "baseline-stale" {
		t.Errorf("one: the row is stale, got %+v", out)
	}
	s.Disable("shellcheck")
	if out := b.Apply(nil, s, analysed, true); len(out.New) != 0 {
		t.Errorf("shellcheck did not run: its rows are not stale, got %+v", out)
	}
}

func TestReadBaseline(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "b.tsv")
	if b, err := ReadBaseline(path); err != nil || len(b) != 0 {
		t.Fatalf("missing file: %v %v", b, err)
	}
	os.WriteFile(path, []byte("# comment\n\nfunction-length\ta.sh\tf\t80\n"), 0o644)
	b, err := ReadBaseline(path)
	if err != nil || b[Key{"function-length", "a.sh", "f"}] != 80 {
		t.Fatalf("baseline = %v, %v", b, err)
	}
	for _, bad := range []string{"a\tb\tc\n", "r\tp\tf\tx\n", "r\tp\tf\t0\n"} {
		os.WriteFile(path, []byte(bad), 0o644)
		if _, err := ReadBaseline(path); err == nil || !strings.Contains(err.Error(), "b.tsv:1") {
			t.Errorf("%q: err = %v", bad, err)
		}
	}
}

func TestShellCheckReadsEachFileOnItsOwnAndFollowsItsSources(t *testing.T) {
	project(t, map[string]string{"a.sh": "source b.sh\n", "b.sh": "echo b\n", "c.sh": "echo c\n"})
	dir := t.TempDir()
	fake, log := filepath.Join(dir, "shellcheck"), filepath.Join(dir, "log")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"$*\" >>"+log+"\necho '{\"comments\":[]}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := cfgWith(t, "shellcheck: {enabled: always, path: "+fake+", args: [-e, SC1091]}\n")
	if _, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{"shellcheck"}}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(log)
	runs := strings.Split(strings.TrimSpace(string(data)), "\n")
	sort.Strings(runs)
	const args = "--format=json1 --severity=warning --external-sources -e SC1091 -- "
	want := []string{args + "a.sh", args + "b.sh", args + "c.sh"}
	if !reflect.DeepEqual(runs, want) {
		t.Errorf("runs =\n%s\nwant\n%s", strings.Join(runs, "\n"), strings.Join(want, "\n"))
	}
}

func TestShellCheck(t *testing.T) {
	project(t, map[string]string{"a.sh": "f() {\n  echo $1\n}\n"})
	// A fake shellcheck: prints one json1 comment per file and exits 1, like
	// the real one when it finds something.
	bin := t.TempDir()
	fake := filepath.Join(bin, "shellcheck")
	script := `#!/bin/sh
for last; do :; done
printf '{"comments":[{"file":"%s","line":2,"endLine":2,"column":8,"endColumn":10,"level":"info","code":2086,"message":"Double quote to prevent globbing and word splitting."}]}' "$last"
exit 1
`
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := cfgWith(t, "shellcheck: {enabled: always, path: "+fake+"}\n")
	r, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{"shellcheck"}})
	if err != nil {
		t.Fatal(err)
	}
	if !r.ShellCheck || rules(r.New) != "SC2086@a.sh:f" || r.New[0].Severity != "note" || r.New[0].Col != 8 {
		t.Fatalf("findings = %+v", r.New)
	}

	cfg = cfgWith(t, "shellcheck: {enabled: always, path: /does/not/exist}\n")
	if _, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{"shellcheck"}}); err != ErrNoShellCheck {
		t.Errorf("missing and required: err = %v", err)
	}
	cfg = cfgWith(t, "shellcheck: {enabled: auto, path: /does/not/exist}\n")
	if r, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{"shellcheck"}}); err != nil || r.ShellCheck {
		t.Errorf("missing and auto: err = %v, ran = %v", err, r.ShellCheck)
	}

	os.WriteFile(fake, []byte("#!/bin/sh\necho boom >&2\nexit 3\n"), 0o755)
	cfg = cfgWith(t, "shellcheck: {enabled: always, path: "+fake+"}\n")
	if _, err := Run(Options{Config: cfg, Paths: []string{"."}, Only: []string{"shellcheck"}}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("shellcheck crash: err = %v", err)
	}
}

func TestParseErrorMessageHasNoPosition(t *testing.T) {
	project(t, map[string]string{"zsh.sh": "f() {\n  local -A x=([a.b]=1)\n}\n"})
	r, err := Run(Options{Config: cfgWith(t, "shellcheck: {enabled: never}\n"), Paths: []string{"."}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.New) != 1 || r.New[0].Line != 2 || strings.Contains(r.New[0].Message, "zsh.sh") {
		t.Errorf("findings = %+v", r.New)
	}
}
