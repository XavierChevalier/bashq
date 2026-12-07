package check_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
	_ "github.com/XavierChevalier/bashq/rules/dynamic-code"
	_ "github.com/XavierChevalier/bashq/rules/functions-per-file"
	_ "github.com/XavierChevalier/bashq/rules/hardcoded-secret"
	_ "github.com/XavierChevalier/bashq/rules/line-length"
	_ "github.com/XavierChevalier/bashq/rules/missing-local"
	_ "github.com/XavierChevalier/bashq/rules/strict-mode"
)

// embeddedFindings runs only rule on a project and returns its findings as
// "path:line:col:function", space-separated.
func embeddedFindings(t *testing.T, rule string, files map[string]string, yaml string) string {
	t.Helper()
	checktest.Project(t, files)
	r, err := check.Run(check.Options{Config: checktest.Config(t, yaml+"shellcheck: {enabled: never}\n"), Paths: []string{"."}, Only: []string{rule}})
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, f := range r.New {
		parts = append(parts, fmt.Sprintf("%s:%d:%d:%s", f.Path, f.Line, f.Col, f.Function))
	}
	return strings.Join(parts, " ")
}

func TestEmbeddedGitHubRun(t *testing.T) {
	workflow := `name: ci
on: push
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: build
        run: |
          echo start
          eval "$x"
`
	got := embeddedFindings(t, "dynamic-code", map[string]string{".github/workflows/ci.yml": workflow}, "")
	if want := ".github/workflows/ci.yml:11:11:jobs.test.steps[build]"; got != want {
		t.Errorf("findings = %q, want %q", got, want)
	}
}

func TestEmbeddedGitHubExpressions(t *testing.T) {
	workflow := `on: push
jobs:
  test:
    steps:
      - run: |
          TOKEN=${{ secrets.TOKEN }}
          echo "${{ github.sha }}" && eval "${{ inputs.cmd }}"
`
	files := map[string]string{".github/workflows/ci.yml": workflow}
	if got := embeddedFindings(t, "hardcoded-secret", files, ""); got != "" {
		t.Errorf("an expression is no literal secret: %q", got)
	}
	// The columns after an expression are kept.
	if got, want := embeddedFindings(t, "dynamic-code", files, ""), ".github/workflows/ci.yml:7:39:jobs.test.steps[0]"; got != want {
		t.Errorf("findings = %q, want %q", got, want)
	}
}

func TestEmbeddedCompositeAction(t *testing.T) {
	action := `name: setup
runs:
  using: composite
  steps:
    - name: install
      shell: bash
      run: eval "$x"
`
	if got, want := embeddedFindings(t, "dynamic-code", map[string]string{"setup/action.yml": action}, ""), "setup/action.yml:7:12:runs.steps[install]"; got != want {
		t.Errorf("findings = %q, want %q", got, want)
	}
}

func TestEmbeddedGitLab(t *testing.T) {
	ci := `stages: [test]
variables:
  X: "1"
default:
  before_script:
    - eval "$a"
.template: &setup
  - echo setup
  - eval "$b"
test:
  stage: test
  script:
    - *setup
    - echo one
    - |
      echo two
      eval "$c"
  after_script: [echo x, eval "$d"]
`
	got := embeddedFindings(t, "dynamic-code", map[string]string{".gitlab-ci.yml": ci}, "")
	want := ".gitlab-ci.yml:6:7:default.before_script .gitlab-ci.yml:9:5:test.script .gitlab-ci.yml:17:7:test.script .gitlab-ci.yml:18:26:test.after_script"
	if got != want {
		t.Errorf("findings =\n%q\nwant\n%q", got, want)
	}
}

func TestEmbeddedDockerfile(t *testing.T) {
	dockerfile := `FROM debian:12 AS build
RUN apt-get update \
    # the compilers
    && apt-get install -y gcc \
    && eval "$a"
RUN ["sh", "-c", "eval \"$b\""]
RUN --mount=type=cache,target=/root/.cache eval "$c"
RUN <<EOF
set -e
eval "$d"
EOF
FROM alpine
SHELL ["pwsh", "-Command"]
RUN eval "$e"
SHELL ["/bin/sh", "-c"]
run eval "$f"
`
	got := embeddedFindings(t, "dynamic-code", map[string]string{"Dockerfile": dockerfile}, "")
	want := "Dockerfile:5:8:build/RUN#1 Dockerfile:7:44:build/RUN#3 Dockerfile:10:1:build/RUN#4 Dockerfile:16:5:stage1/RUN#2"
	if got != want {
		t.Errorf("findings =\n%q\nwant\n%q", got, want)
	}
}

func TestEmbeddedMakefile(t *testing.T) {
	makefile := "VERSION := 1.0\n" +
		"CC = gcc\n" +
		".PHONY: build test\n" +
		"\n" +
		"build: main.c\n" +
		"\t@echo building $(VERSION)\n" +
		"\t-eval \"$$cmd\"\n" +
		"# a comment in the recipe\n" +
		"\tfor f in *.c; do \\\n" +
		"\t  eval \"$$f\"; \\\n" +
		"\tdone\n" +
		"\n" +
		"test: build ; eval \"$$t\"\n" +
		"\n" +
		"%.o: %.c\n" +
		"\t$(CC) -c $< -o $@ && eval \"$(FLAGS)\"\n"
	got := embeddedFindings(t, "dynamic-code", map[string]string{"Makefile": makefile}, "")
	want := "Makefile:7:3:build Makefile:10:4:build Makefile:13:15:test Makefile:16:23:%.o"
	if got != want {
		t.Errorf("findings =\n%q\nwant\n%q", got, want)
	}
	// $(VAR) and $@ are placeholders, not literals: no secret, no /tmp path.
	secret := "deploy:\n\tTOKEN=$(TOKEN) ./deploy.sh\n\tcp a $(TMP)/b\n"
	if got := embeddedFindings(t, "hardcoded-secret", map[string]string{"Makefile": secret}, ""); got != "" {
		t.Errorf("hardcoded-secret = %q", got)
	}
}

func TestEmbeddedParseErrors(t *testing.T) {
	files := map[string]string{
		// A snippet that is not valid bash: the error is at its host line.
		".github/workflows/a.yml": "on: push\njobs:\n  t:\n    steps:\n      - run: |\n          echo ok\n          if true; then\n",
		// A host that is not valid YAML.
		".github/workflows/b.yml": "on: push\njobs:\n  t: [\n",
	}
	got := embeddedFindings(t, "parse-error", files, "")
	if !strings.HasPrefix(got, ".github/workflows/a.yml:7:") || !strings.Contains(got, " .github/workflows/b.yml:3:") {
		t.Errorf("findings = %q", got)
	}
}

func TestEmbeddedFunctionsAndSkippedRules(t *testing.T) {
	long := strings.Repeat("x", 120)
	var many strings.Builder
	for i := range 31 {
		fmt.Fprintf(&many, "          f%d() { :; }\n", i)
	}
	workflow := "on: push\njobs:\n  t:\n    steps:\n      - run: |\n" +
		"          f() {\n            n=1\n          }\n" +
		"          echo " + long + "\n" + many.String()
	files := map[string]string{".github/workflows/ci.yml": workflow}
	// A function of a snippet is named after it: unit/name.
	if got, want := embeddedFindings(t, "missing-local", files, ""), ".github/workflows/ci.yml:7:13:jobs.t.steps[0]/f"; got != want {
		t.Errorf("missing-local = %q, want %q", got, want)
	}
	// Rules about a whole file or its layout do not apply.
	for _, rule := range []string{"line-length", "functions-per-file", "strict-mode"} {
		if got := embeddedFindings(t, rule, files, ""); got != "" {
			t.Errorf("%s applies to a snippet: %q", rule, got)
		}
	}
}

func TestEmbeddedBaselineKeysAreStable(t *testing.T) {
	step := "      - name: deploy\n        run: |\n          eval \"$x\"\n"
	dir := checktest.Project(t, map[string]string{".github/workflows/ci.yml": "on: push\njobs:\n  t:\n    steps:\n" + step})
	cfg := checktest.Config(t, "shellcheck: {enabled: never}\n")
	baseline := dir + "/b.tsv"
	r, err := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"dynamic-code"}})
	if err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	check.NewBaseline(r.All).Write(&buf)
	if !strings.Contains(buf.String(), "dynamic-code\t.github/workflows/ci.yml\tjobs.t.steps[deploy]\t1\n") {
		t.Fatalf("baseline =\n%s", buf.String())
	}
	writeFile(t, baseline, buf.String())
	// A step added before it moves its lines, not its key.
	writeFile(t, ".github/workflows/ci.yml", "on: push\njobs:\n  t:\n    steps:\n      - run: echo first\n"+step)
	r, _ = check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"dynamic-code"}, Baseline: baseline, Ratchet: true})
	if len(r.New) != 0 || r.Baselined != 1 {
		t.Errorf("after an edit elsewhere: new = %+v, baselined = %d", r.New, r.Baselined)
	}
}

func TestEmbeddedDuplication(t *testing.T) {
	var body strings.Builder
	for i := range 12 {
		fmt.Fprintf(&body, "          step_%c --flag\n", 'a'+i)
	}
	workflow := "on: push\njobs:\n  t:\n    steps:\n      - id: one\n        run: |\n" + body.String() +
		"      - id: two\n        run: |\n" + body.String()
	checktest.Project(t, map[string]string{".github/workflows/ci.yml": workflow})
	cfg := checktest.Config(t, "duplication: {min-units: 10, min-lines: 10}\nshellcheck: {enabled: never}\n")
	r, err := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"duplication"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.New) != 1 {
		t.Fatalf("findings = %+v", r.New)
	}
	f := r.New[0]
	if f.Path != ".github/workflows/ci.yml" || f.Line != 21 || f.Function != "jobs.t.steps[two]" ||
		f.Related == nil || f.Related.Path != ".github/workflows/ci.yml" || f.Related.Line != 7 {
		t.Errorf("finding = %+v related %+v", f, f.Related)
	}
}

func TestEmbeddedDiscoveryAndSwitch(t *testing.T) {
	files := map[string]string{
		"Makefile":                     "x:\n\teval \"$$a\"\n",
		"docker/app.Dockerfile":        "FROM a\nRUN eval \"$b\"\n",
		"ci/build.gitlab-ci.yml":       "b:\n  script: [eval \"$c\"]\n",
		"other/workflows/no.yml":       "jobs: {t: {steps: [{run: eval \"$d\"}]}}\n",
		".github/workflows/ci.yaml":    "jobs: {t: {steps: [{run: eval \"$e\"}]}}\n",
		"lib/notes.yml":                "run: eval \"$f\"\n",
		"tools/mk/common.mk":           "y:\n\teval \"$$g\"\n",
		".github/actions/x/action.yml": "runs: {steps: [{shell: bash, run: eval \"$h\"}]}\n",
	}
	got := embeddedFindings(t, "dynamic-code", files, "")
	for _, want := range []string{"Makefile:2", "docker/app.Dockerfile:2", "ci/build.gitlab-ci.yml:2", ".github/workflows/ci.yaml:1", "tools/mk/common.mk:2", ".github/actions/x/action.yml:1"} {
		if !strings.Contains(got, want+":") {
			t.Errorf("%s not analysed: %q", want, got)
		}
	}
	for _, not := range []string{"other/workflows", "lib/notes.yml"} {
		if strings.Contains(got, not) {
			t.Errorf("%s is no host file: %q", not, got)
		}
	}
	// Turned off, directories yield scripts only; a host named on the
	// command line is still analysed.
	cfg := checktest.Config(t, "embedded: {enabled: false}\nshellcheck: {enabled: never}\n")
	r, err := check.Run(check.Options{Config: cfg, Paths: []string{"."}, Only: []string{"dynamic-code"}})
	if err != nil || len(r.New) != 0 {
		t.Errorf("embedded off: findings = %+v, err = %v", r.New, err)
	}
	r, _ = check.Run(check.Options{Config: cfg, Paths: []string{"Makefile"}, Only: []string{"dynamic-code"}})
	if len(r.New) != 1 {
		t.Errorf("a host named on the command line: findings = %+v", r.New)
	}
}

func TestEmbeddedEdgeCases(t *testing.T) {
	files := map[string]string{
		// A heredoc given to a command is text, not code.
		"Dockerfile": "FROM a\nRUN cat <<EOF > /etc/motd\neval \"$text\"\nEOF\nRUN eval \"$x\"\n",
		// define blocks are not recipes; conditionals do not end one; an
		// assignment with ::= is not a rule.
		"Makefile": "define TEMPLATE\nall:\n\teval \"$$no1\"\nendef\n" +
			"V ::= 1\n" +
			"run:\n\techo a\nifeq ($(OS),Linux)\n\teval \"$$yes\"\nendif\n",
		// A folded scalar is joined into one line.
		".github/workflows/f.yml": "jobs:\n  t:\n    steps:\n      - run: >\n          echo a\n          && eval \"$y\"\n",
	}
	got := embeddedFindings(t, "dynamic-code", files, "")
	want := ".github/workflows/f.yml:5:21:jobs.t.steps[0] Dockerfile:5:5:stage0/RUN#2 Makefile:9:2:run"
	if got != want {
		t.Errorf("findings =\n%q\nwant\n%q", got, want)
	}
}

func TestEmbeddedShellCheck(t *testing.T) {
	checktest.Project(t, map[string]string{
		".github/workflows/ci.yml": "on: push\njobs:\n  t:\n    steps:\n      - run: |\n          echo $1\n",
		"a.sh":                     "echo $1\n",
	})
	// A fake shellcheck: one comment per file, on the line holding "echo",
	// column 6; it fails on a file that does not exist.
	bin := t.TempDir()
	fake := bin + "/shellcheck"
	writeFile(t, fake, `#!/bin/sh
out=""
seen=false
for f; do
  [ "$seen" = true ] || { [ "$f" = "--" ] && seen=true; continue; }
  [ -f "$f" ] || { echo "no such file: $f" >&2; exit 2; }
  line=$(grep -n echo "$f" | cut -d: -f1)
  out="$out${out:+,}{\"file\":\"$f\",\"line\":$line,\"endLine\":$line,\"column\":6,\"endColumn\":8,\"level\":\"info\",\"code\":2086,\"message\":\"Double quote.\"}"
done
printf '{"comments":[%s]}' "$out"
exit 1
`)
	os.Chmod(fake, 0o755)
	r, err := check.Run(check.Options{Config: checktest.Config(t, "shellcheck: {enabled: always, path: "+fake+"}\n"), Paths: []string{"."}, Only: []string{"shellcheck"}})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range r.New {
		got = append(got, fmt.Sprintf("%s:%s:%d:%d:%s", f.Rule, f.Path, f.Line, f.Col, f.Function))
	}
	want := "SC2086:.github/workflows/ci.yml:6:16:jobs.t.steps[0] SC2086:a.sh:1:6:(top level)"
	if strings.Join(got, " ") != want {
		t.Errorf("findings =\n%q\nwant\n%q", strings.Join(got, " "), want)
	}
}

func TestEmbeddedMetrics(t *testing.T) {
	checktest.Project(t, map[string]string{".github/workflows/ci.yml": "on: push\njobs:\n  t:\n    steps:\n      - name: b\n        run: |\n          echo a\n          echo b\n"})
	a := check.Analyze([]string{".github/workflows/ci.yml"}, nil)
	if len(a.Files) != 1 {
		t.Fatalf("files = %d, errors = %+v", len(a.Files), a.Errors)
	}
	f := a.Files[0]
	if f.Path != ".github/workflows/ci.yml#jobs.t.steps[b]" || f.Lines != 2 || f.CodeLines != 2 ||
		f.TopLevel.Line != 7 || f.TopLevel.Lines != 2 {
		t.Errorf("file = %s, %d lines, %d of code; top level at %d, %d lines", f.Path, f.Lines, f.CodeLines, f.TopLevel.Line, f.TopLevel.Lines)
	}
}

func TestEmbeddedEmptySnippets(t *testing.T) {
	files := map[string]string{
		"Dockerfile":               "FROM a\nRUN <<EOF\nEOF\n",
		".github/workflows/ci.yml": "jobs:\n  t:\n    steps:\n      - run: ''\n",
		".gitlab-ci.yml":           "t:\n  script: []\n",
		"Makefile":                 "all:\n",
	}
	if got := embeddedFindings(t, "parse-error", files, ""); got != "" {
		t.Errorf("findings = %q", got)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestEmbeddedGitHubShells(t *testing.T) {
	workflow := `on: push
defaults:
  run:
    shell: pwsh
jobs:
  win:
    runs-on: windows-latest
    steps:
      - run: Invoke-Expression $x
  linux:
    runs-on: ubuntu-latest
    defaults:
      run:
        shell: bash
    steps:
      - id: a
        run: eval "$x"
      - run: eval "$y"
        shell: python
      - run: eval "$z"
        shell: sh -e {0}
`
	got := embeddedFindings(t, "dynamic-code", map[string]string{".github/workflows/ci.yml": workflow}, "")
	if want := ".github/workflows/ci.yml:17:14:jobs.linux.steps[a] .github/workflows/ci.yml:20:14:jobs.linux.steps[2]"; got != want {
		t.Errorf("findings = %q, want %q", got, want)
	}
}
