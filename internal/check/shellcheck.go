package check

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/XavierChevalier/bashq/internal/config"
)

// shellCheckBatch is the most files given to one shellcheck run.
const shellCheckBatch = 200

// ErrNoShellCheck is returned when shellcheck is required and missing.
var ErrNoShellCheck = errors.New("shellcheck not found on the PATH (install it, or set shellcheck.enabled: never)")

// ShellCheckAvailable reports whether ShellCheck runs with this
// configuration: an error when it is required and missing.
func ShellCheckAvailable(cfg config.ShellCheck) (bool, error) {
	if cfg.Enabled == "never" {
		return false, nil
	}
	if _, err := exec.LookPath(cfg.Path); err != nil {
		if cfg.Enabled == "always" {
			return false, ErrNoShellCheck
		}
		return false, nil
	}
	return true, nil
}

type shellCheckComment struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	EndLine   int    `json:"endLine"`
	Column    int    `json:"column"`
	EndColumn int    `json:"endColumn"`
	Level     string `json:"level"`
	Code      int    `json:"code"`
	Message   string `json:"message"`
}

// ShellCheckFindings runs ShellCheck on the analysed files, in parallel
// batches, and returns its comments as findings, attributed to the function
// they are in.
func (a *Analysis) ShellCheckFindings(cfg config.ShellCheck) ([]Finding, error) {
	// The snippets of host files (workflows, Dockerfiles…) are not files:
	// ShellCheck reads them from temporary files, as bash. Their sources
	// keep the lines of their host, so its lines are the host's.
	var scripts, snippets []string
	virtual := map[string]string{}
	var dir string
	for _, f := range a.Files {
		if _, ok := a.embedded[f.Path]; !ok {
			scripts = append(scripts, f.Path)
			continue
		}
		if dir == "" {
			var err error
			if dir, err = os.MkdirTemp("", "bashq-embedded-"); err != nil {
				return nil, err
			}
			defer os.RemoveAll(dir)
		}
		tmp := filepath.Join(dir, fmt.Sprintf("%d.sh", len(snippets)))
		if err := os.WriteFile(tmp, a.sources[f.Path].src, 0o600); err != nil {
			return nil, err
		}
		virtual[tmp] = f.Path
		snippets = append(snippets, tmp)
	}

	type batch struct {
		paths []string
		extra []string
	}
	var batches []batch
	size := min(shellCheckBatch, max(1, (len(scripts)+runtime.GOMAXPROCS(0)-1)/runtime.GOMAXPROCS(0)))
	for start := 0; start < len(scripts); start += size {
		batches = append(batches, batch{paths: scripts[start:min(start+size, len(scripts))]})
	}
	for start := 0; start < len(snippets); start += shellCheckBatch {
		batches = append(batches, batch{paths: snippets[start:min(start+shellCheckBatch, len(snippets))], extra: []string{"--shell=bash"}})
	}

	comments := make([][]shellCheckComment, len(batches))
	errs := make([]error, len(batches))
	var wg sync.WaitGroup
	for i, b := range batches {
		wg.Go(func() { comments[i], errs[i] = runShellCheck(cfg, b.extra, b.paths) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	var out []Finding
	for _, batch := range comments {
		for _, c := range batch {
			if v, ok := virtual[c.File]; ok {
				c.File = v
			}
			out = append(out, a.shellCheckFinding(c))
		}
	}
	return a.toHosts(out), nil
}

func runShellCheck(cfg config.ShellCheck, extra, paths []string) ([]shellCheckComment, error) {
	args := []string{"--format=json1", "--severity=" + cfg.Severity}
	args = append(args, extra...)
	args = append(args, cfg.Args...)
	args = append(args, "--")
	args = append(args, paths...)
	cmd := exec.Command(cfg.Path, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	// shellcheck exits 1 when it found something: that is not a failure.
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		return nil, fmt.Errorf("shellcheck: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	var report struct {
		Comments []shellCheckComment `json:"comments"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		return nil, fmt.Errorf("shellcheck: cannot read its json1 output: %v", err)
	}
	return report.Comments, nil
}

func (a *Analysis) shellCheckFinding(c shellCheckComment) Finding {
	f := Finding{
		Rule:     fmt.Sprintf("SC%d", c.Code),
		Location: Location{Path: c.File, Line: c.Line, Col: c.Column},
		Value:    1,
		Severity: shellCheckSeverity(c.Level),
		Message:  c.Message,
	}
	if c.EndLine > c.Line {
		f.EndLine = c.EndLine
	}
	if file := a.File(c.File); file != nil {
		f.Function = file.FunctionAt(c.Line).Name
	}
	return f
}

// shellCheckSeverity maps ShellCheck levels to SARIF levels.
func shellCheckSeverity(level string) string {
	switch level {
	case "error":
		return "error"
	case "warning":
		return "warning"
	default:
		return "note"
	}
}
