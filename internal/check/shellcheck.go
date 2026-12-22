package check

import (
	"bytes"
	"cmp"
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

// ShellCheckFindings runs ShellCheck on the analysed files, one per CPU at a
// time, and returns its comments as findings, attributed to the function they
// are in. The files whose comments are in cacheDir ("" for no cache) are not
// read again.
func (a *Analysis) ShellCheckFindings(cfg config.ShellCheck, cacheDir string) ([]Finding, error) {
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

	type job struct {
		path  string
		extra []string
	}
	var jobs []job
	for _, p := range scripts {
		jobs = append(jobs, job{path: p})
	}
	for _, p := range snippets {
		jobs = append(jobs, job{p, []string{"--shell=bash"}})
	}

	// One process per file: ShellCheck starts in milliseconds, and a big file
	// keeps one CPU busy, not the files that would share its process.
	comments := make([][]shellCheckComment, len(jobs))
	errs := make([]error, len(jobs))
	cache := newShellCheckCache(cacheDir, cfg, a)
	cpus := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, j := range jobs {
		key := ""
		if cache != nil {
			key = cache.key(cmp.Or(virtual[j.path], j.path), j.extra)
			if found, ok := cache.read(key); ok {
				for k := range found {
					found[k].File = j.path
				}
				comments[i] = found
				continue
			}
		}
		cpus <- struct{}{}
		wg.Go(func() {
			defer func() { <-cpus }()
			comments[i], errs[i] = runShellCheck(cfg, j.extra, j.path)
			if cache != nil && errs[i] == nil {
				cache.write(key, comments[i])
			}
		})
	}
	wg.Wait()
	if cache != nil {
		cache.trim()
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	var out []Finding
	for _, found := range comments {
		for _, c := range found {
			if v, ok := virtual[c.File]; ok {
				c.File = v
			}
			out = append(out, a.shellCheckFinding(c))
		}
	}
	return a.toHosts(out), nil
}

func runShellCheck(cfg config.ShellCheck, extra []string, path string) ([]shellCheckComment, error) {
	// Without --external-sources, ShellCheck follows a source only when that
	// file is an argument of the same run: the findings would depend on how
	// the files are split between the runs.
	args := []string{"--format=json1", "--severity=" + cfg.Severity, "--external-sources"}
	args = append(args, extra...)
	args = append(args, cfg.Args...)
	args = append(args, "--", path)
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
