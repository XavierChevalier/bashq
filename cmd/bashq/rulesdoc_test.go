package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"mvdan.cc/sh/v3/syntax"
)

// The pages of docs/rules/ hold the proof of their rule: code blocks that
// write files, and console blocks whose commands this test runs with bash,
// comparing what they print with what the page shows. See "How the examples
// are checked" in docs/rules/README.md.
//
//	```bash file=build.sh        writes build.sh (mode=755 makes it executable)
//	```console                   runs each "$ " line, "> " lines continue an
//	                             incomplete one;
//	                             the lines after it are its expected output
//	```console requires=ssh,curl skipped when a command is not installed
//	```bash run                  runs the block, output not compared
//
// Blocks between a "<!--" line and a "-->" line run but do not show on the
// page: servers, fixtures. Expected output may use "…": alone on a line it
// matches any number of lines, inside a line any text.

// docBlock is a fenced block of a rule page.
type docBlock struct {
	kind     string // file, console or run
	info     map[string]string
	body     []string
	start    int // index of the first body line in the page
	commands []docCommand
}

// docCommand is a "$ " command of a console block and the output it shows.
type docCommand struct {
	text     string
	expected []string
	at, end  int // lines of the expected output in the page: [at, end)
}

var fenceInfo = regexp.MustCompile(`^(\w+)(.*)$`)

// parseRulePage returns the blocks of a page that the test runs.
func parseRulePage(lines []string) ([]*docBlock, error) {
	var blocks []*docBlock
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "```") || len(lines[i]) == 3 {
			continue
		}
		m := fenceInfo.FindStringSubmatch(strings.TrimPrefix(lines[i], "```"))
		info := map[string]string{}
		for _, f := range strings.Fields(m[2]) {
			k, v, _ := strings.Cut(f, "=")
			info[k] = v
		}
		end := i + 1
		for end < len(lines) && lines[end] != "```" {
			end++
		}
		if end == len(lines) {
			return nil, fmt.Errorf("line %d: block never closed", i+1)
		}
		b := &docBlock{info: info, body: lines[i+1 : end], start: i + 1}
		switch {
		case info["file"] != "":
			b.kind = "file"
		case m[1] == "console":
			b.kind = "console"
			b.commands = parseCommands(b.body, b.start)
		case m[1] == "bash" && hasKey(info, "run"):
			b.kind = "run"
		}
		if b.kind != "" {
			blocks = append(blocks, b)
		}
		i = end
	}
	return blocks, nil
}

func hasKey(m map[string]string, k string) bool { _, ok := m[k]; return ok }

// parseCommands splits a console block into its commands and their output.
func parseCommands(body []string, start int) []docCommand {
	var cmds []docCommand
	for i := 0; i < len(body); {
		if !strings.HasPrefix(body[i], "$ ") {
			i++ // output before the first command: not checked
			continue
		}
		text := strings.TrimPrefix(body[i], "$ ")
		i++
		// A "> " line continues the command only while it is incomplete, as
		// bash's prompt does: otherwise it is output (diff prints "> ").
		for i < len(body) && strings.HasPrefix(body[i], "> ") && incomplete(text) {
			text += "\n" + strings.TrimPrefix(body[i], "> ")
			i++
		}
		c := docCommand{text: text, at: start + i}
		for i < len(body) && !strings.HasPrefix(body[i], "$ ") {
			c.expected = append(c.expected, body[i])
			i++
		}
		c.end = start + i
		cmds = append(cmds, c)
	}
	return cmds
}

// incomplete reports whether bash would ask for more lines of a command.
func incomplete(text string) bool {
	_, err := syntax.NewParser().Parse(strings.NewReader(text+"\n"), "")
	return err != nil && syntax.IsIncomplete(err)
}

// outputMatches reports whether actual matches expected, where "…" alone on
// a line matches any lines, and inside a line any text.
func outputMatches(expected, actual []string) bool {
	if len(expected) == 0 {
		return len(actual) == 0
	}
	if expected[0] == "…" {
		for i := 0; i <= len(actual); i++ {
			if outputMatches(expected[1:], actual[i:]) {
				return true
			}
		}
		return false
	}
	if len(actual) == 0 || !lineMatches(expected[0], actual[0]) {
		return false
	}
	return outputMatches(expected[1:], actual[1:])
}

func lineMatches(expected, actual string) bool {
	if !strings.Contains(expected, "…") {
		return expected == actual
	}
	parts := strings.Split(expected, "…")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile("^" + strings.Join(parts, ".*") + "$").MatchString(actual)
}

// marker separates the output of the commands of a session.
const marker = "\x1e bashq-doc-command "

var (
	bashqOnce sync.Once
	bashqDir  string
	bashqErr  error
)

// bashqBinary builds bashq once, for the commands of the pages.
func bashqBinary(t *testing.T) string {
	bashqOnce.Do(func() {
		bashqDir, bashqErr = os.MkdirTemp("", "bashq-doc-")
		if bashqErr == nil {
			out, err := exec.Command("go", "build", "-o", filepath.Join(bashqDir, "bashq"), ".").CombinedOutput()
			if err != nil {
				bashqErr = fmt.Errorf("go build: %v\n%s", err, out)
			}
		}
	})
	if bashqErr != nil {
		t.Fatal(bashqErr)
	}
	return bashqDir
}

// TestRulePages runs the examples of every page of docs/rules/ that has
// some, and checks they print what the page shows.
func TestRulePages(t *testing.T) {
	if testing.Short() {
		t.Skip("runs bash")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not installed")
	}
	pages, err := filepath.Glob("../../docs/rules/*.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		name := strings.TrimSuffix(filepath.Base(page), ".md")
		if name == "README" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			runRulePage(t, page)
		})
	}
}

func runRulePage(t *testing.T, page string) {
	src, err := os.ReadFile(page)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(src), "\n"), "\n")
	blocks, err := parseRulePage(lines)
	if err != nil {
		t.Fatalf("%s: %v", page, err)
	}
	if !hasConsole(blocks) {
		return
	}
	dir := t.TempDir()
	var script strings.Builder
	script.WriteString("exec 2>&1 </dev/null\ncd \"$DOC_DIR\" || exit 1\n")
	var cmds []*docCommand // in the order of the markers; nil for run blocks
	for _, b := range blocks {
		if missing := missingCommand(b.info["requires"]); missing != "" {
			t.Logf("line %d: skipped, %s not installed", b.start, missing)
			continue
		}
		switch b.kind {
		case "file":
			// Written by the session, in order: a later block may rewrite it.
			fmt.Fprintf(&script, "mkdir -p -- \"$DOC_DIR/$(dirname -- %q)\" && cat >\"$DOC_DIR\"/%q <<'BASHQ_DOC_EOF'\n%s\nBASHQ_DOC_EOF\n",
				b.info["file"], b.info["file"], strings.Join(b.body, "\n"))
			if b.info["mode"] != "" {
				fmt.Fprintf(&script, "chmod %s \"$DOC_DIR\"/%q\n", b.info["mode"], b.info["file"])
			}
		case "run":
			fmt.Fprintf(&script, "printf '%s%d\\n'\n%s\n", marker, len(cmds), strings.Join(b.body, "\n"))
			cmds = append(cmds, nil)
		case "console":
			for i := range b.commands {
				fmt.Fprintf(&script, "printf '%s%d\\n'\n%s\n", marker, len(cmds), b.commands[i].text)
				cmds = append(cmds, &b.commands[i])
			}
		}
	}
	fmt.Fprintf(&script, "printf '%s%d\\n'\n", marker, len(cmds))

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "--norc", "--noprofile", "-c", script.String())
	cmd.Env = append(os.Environ(),
		"DOC_DIR="+dir, "HOME="+dir, "LC_ALL=C.UTF-8", "NO_COLOR=1", "TERM=dumb",
		"PATH="+bashqBinary(t)+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	// A server left in the background keeps the output open: stop reading
	// shortly after bash exits.
	cmd.WaitDelay = 2 * time.Second
	var out bytes.Buffer
	cmd.Stdout = &out
	runErr := cmd.Run()
	if cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // servers left running
	}
	outputs, last := splitOutputs(out.String(), len(cmds))
	if last != len(cmds) {
		t.Errorf("%s: the session stopped after command %d of %d (%v); its output:\n%s", page, last, len(cmds), runErr, out.String())
	}
	rewrite := map[*docCommand][]string{}
	for i, c := range cmds {
		if c == nil || i >= len(outputs) {
			continue
		}
		if !outputMatches(c.expected, outputs[i]) {
			if *update {
				rewrite[c] = outputs[i]
				continue
			}
			t.Errorf("%s:%d: $ %s\nexpected:\n%s\nactual:\n%s", page, c.at, c.text,
				indent(c.expected), indent(outputs[i]))
		}
	}
	if len(rewrite) > 0 {
		writeOutputs(t, page, lines, rewrite)
	}
}

func hasConsole(blocks []*docBlock) bool {
	for _, b := range blocks {
		if b.kind == "console" {
			return true
		}
	}
	return false
}

func missingCommand(requires string) string {
	for _, c := range strings.Split(requires, ",") {
		if c == "" {
			continue
		}
		if _, err := exec.LookPath(c); err != nil {
			return c
		}
	}
	return ""
}

// splitOutputs cuts the session's output at the markers. It returns the
// output of each command, and the number of the last marker seen.
func splitOutputs(out string, n int) ([][]string, int) {
	outputs := make([][]string, n)
	last := -1
	current := -1
	for _, line := range strings.Split(out, "\n") {
		if rest, ok := strings.CutPrefix(line, marker); ok {
			fmt.Sscan(rest, &current)
			last = current
			continue
		}
		if current >= 0 && current < n {
			outputs[current] = append(outputs[current], strings.TrimRight(line, " \t"))
		}
	}
	for i := range outputs {
		for len(outputs[i]) > 0 && outputs[i][len(outputs[i])-1] == "" {
			outputs[i] = outputs[i][:len(outputs[i])-1]
		}
	}
	return outputs, last
}

func indent(lines []string) string {
	if len(lines) == 0 {
		return "    (nothing)"
	}
	return "    " + strings.Join(lines, "\n    ")
}

// writeOutputs replaces, in the page, the expected output of the commands
// that printed something else (go test -update).
func writeOutputs(t *testing.T, page string, lines []string, rewrite map[*docCommand][]string) {
	var out []string
	for i := 0; i < len(lines); {
		var hit *docCommand
		for c := range rewrite {
			if c.at == i {
				hit = c
			}
		}
		if hit == nil {
			out = append(out, lines[i])
			i++
			continue
		}
		out = append(out, rewrite[hit]...)
		i = hit.end
		if hit.end == hit.at { // no expected output: nothing to skip
			out = append(out, lines[i])
			i++
		}
	}
	if err := os.WriteFile(page, []byte(strings.Join(out, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
