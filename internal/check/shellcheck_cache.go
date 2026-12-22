package check

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/config"
)

// shellCheckCache keeps the comments ShellCheck made on a script, under a
// key of all they depend on: ShellCheck's version and arguments, its
// configuration files, the script and every file it may source. Nothing is
// ever stale: what changes gets another key.
type shellCheckCache struct {
	dir  string
	a    *Analysis
	base []byte // what the keys of all the scripts start with
	// sourceDirs are the --source-path directories of the arguments.
	sourceDirs []string
	files      map[string]*cachedSource
}

// cachedSource is a file and the names of the files it sources.
type cachedSource struct {
	src   []byte
	names []string
	dirs  []string // its source-path directives
}

// shellCheckCacheAge is how long an entry no run reads is kept.
const shellCheckCacheAge = 30 * 24 * time.Hour

// newShellCheckCache returns nil, for no cache, without a directory or when
// ShellCheck does not tell its version.
func newShellCheckCache(dir string, cfg config.ShellCheck, a *Analysis) *shellCheckCache {
	if dir == "" || os.MkdirAll(dir, 0o755) != nil {
		return nil
	}
	version, err := exec.Command(cfg.Path, "--version").Output()
	if err != nil {
		return nil
	}
	var base bytes.Buffer
	fmt.Fprintf(&base, "1\n%s\n%q\n%q\n%q\n", version, cfg.Severity, cfg.Args, os.Getenv("SHELLCHECK_OPTS"))
	// An argument may name a file: --rcfile=ci.shellcheckrc.
	for _, arg := range cfg.Args {
		if data, err := os.ReadFile(arg[strings.Index(arg, "=")+1:]); err == nil {
			fmt.Fprintf(&base, "%x\n", sha256.Sum256(data))
		}
	}
	c := &shellCheckCache{dir: dir, a: a, base: base.Bytes(), files: map[string]*cachedSource{}}
	options := strings.Join(cfg.Args, " ") + " " + os.Getenv("SHELLCHECK_OPTS")
	for _, m := range regexp.MustCompile(`(?:^|\s)(?:-P\s*|--source-path[= ])(\S+)`).FindAllStringSubmatch(options, -1) {
		c.sourceDirs = append(c.sourceDirs, strings.Split(m[1], ":")...)
	}
	return c
}

var (
	sourceDirective     = regexp.MustCompile(`\bshellcheck\s.*\bsource=["']?([^\s"']+)`)
	sourcePathDirective = regexp.MustCompile(`\bsource-path=["']?([^\s"']+)`)
)

// file returns a file ShellCheck may read, nil when there is none.
func (c *shellCheckCache) file(path string) *cachedSource {
	if f, ok := c.files[path]; ok {
		return f
	}
	src, tree := c.a.sources[path].src, c.a.sources[path].tree
	if tree == nil {
		if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
			c.files[path] = nil
			return nil
		}
		src, _ = os.ReadFile(path)
		// What parses before an error is still in the tree.
		tree, _ = syntax.NewParser(syntax.KeepComments(true)).Parse(bytes.NewReader(src), path)
	}
	f := &cachedSource{src: src}
	for _, m := range sourceDirective.FindAllSubmatch(src, -1) {
		f.names = append(f.names, string(m[1]))
	}
	for _, m := range sourcePathDirective.FindAllSubmatch(src, -1) {
		f.dirs = append(f.dirs, string(m[1]))
	}
	if tree != nil {
		syntax.Walk(tree, func(n syntax.Node) bool {
			s, ok := n.(*syntax.Stmt)
			if !ok || sourceOverridden(s) {
				return true
			}
			if call, ok := s.Cmd.(*syntax.CallExpr); ok && len(call.Args) > 1 {
				if name, _ := Static(call.Args[0]); name == "source" || name == "." {
					for _, w := range call.Args[1:] {
						if s := deadcodeLiteralSuffix(w); s != "" {
							f.names = append(f.names, s)
						}
					}
				}
			}
			return true
		})
	}
	c.files[path] = f
	return f
}

// sourceOverridden reports whether a # shellcheck source=… directive stands
// on the lines before a statement: ShellCheck then follows it, not the word.
func sourceOverridden(s *syntax.Stmt) bool {
	for _, c := range s.Comments {
		if c.Pos().Line() < s.Pos().Line() && strings.HasPrefix(strings.TrimSpace(c.Text), "shellcheck ") && sourceDirective.MatchString(c.Text) {
			return true
		}
	}
	return false
}

// rcFiles returns the content of the configuration files ShellCheck may
// read for a script: in its directory, a parent, or the user's.
func rcFiles(script string) (contents [][]byte) {
	var paths []string
	if abs, err := filepath.Abs(script); err == nil {
		for dir := filepath.Dir(abs); ; dir = filepath.Dir(dir) {
			paths = append(paths, filepath.Join(dir, ".shellcheckrc"), filepath.Join(dir, "shellcheckrc"))
			if dir == filepath.Dir(dir) {
				break
			}
		}
	}
	if dir, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(dir, "shellcheckrc"))
	}
	if dir, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(dir, ".shellcheckrc"), filepath.Join(dir, ".config", "shellcheckrc"))
	}
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			contents = append(contents, data)
		}
	}
	return contents
}

// key returns the name of the entry of a script. ShellCheck does not say
// which files it followed, so the key holds every file it could have: each
// name after source, in every directory ShellCheck may look in.
func (c *shellCheckCache) key(script string, extra []string) string {
	h := sha256.New()
	h.Write(c.base)
	fmt.Fprintf(h, "%q %q\n", script, extra)
	dirs := append([]string{".", filepath.Dir(script)}, c.sourceDirs...)
	for _, rc := range rcFiles(script) {
		fmt.Fprintf(h, "rc %x\n", sha256.Sum256(rc))
		for _, m := range sourcePathDirective.FindAllSubmatch(rc, -1) {
			dirs = append(dirs, string(m[1]))
		}
	}
	seen := map[string]bool{script: true}
	queue := []string{script}
	for i := 0; i < len(queue); i++ {
		f := c.file(queue[i])
		if f == nil {
			continue
		}
		fmt.Fprintf(h, "%q %x\n", queue[i], sha256.Sum256(f.src))
		dirs = append(dirs, f.dirs...)
		if d := filepath.Dir(queue[i]); !slices.Contains(dirs, d) {
			dirs = append(dirs, d)
		}
		for _, name := range f.names {
			var next []string
			if filepath.IsAbs(name) {
				next = append(next, filepath.Clean(name))
			}
			for _, d := range dirs {
				d = strings.Replace(d, "SCRIPTDIR", filepath.Dir(script), 1)
				next = append(next, filepath.Join(d, name))
			}
			for _, p := range next {
				if !seen[p] {
					seen[p] = true
					queue = append(queue, p)
				}
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (c *shellCheckCache) read(key string) ([]shellCheckComment, bool) {
	path := filepath.Join(c.dir, key+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var comments []shellCheckComment
	if json.Unmarshal(data, &comments) != nil {
		return nil, false
	}
	now := time.Now()
	_ = os.Chtimes(path, now, now) // in use: trim keeps it
	return comments, true
}

// write stores an entry. A cache that cannot be written only costs time.
func (c *shellCheckCache) write(key string, comments []shellCheckComment) {
	data, err := json.Marshal(comments)
	if err != nil {
		return
	}
	tmp, err := os.CreateTemp(c.dir, "tmp-")
	if err != nil {
		return
	}
	_, err = io.Copy(tmp, bytes.NewReader(data))
	if tmp.Close() != nil || err != nil || os.Rename(tmp.Name(), filepath.Join(c.dir, key+".json")) != nil {
		_ = os.Remove(tmp.Name())
	}
}

// trim removes, once a day at most, the entries no run has read for long.
func (c *shellCheckCache) trim() {
	marker := filepath.Join(c.dir, "trimmed")
	if st, err := os.Stat(marker); err == nil && time.Since(st.ModTime()) < 24*time.Hour {
		return
	}
	if os.WriteFile(marker, nil, 0o644) != nil {
		return
	}
	entries, _ := os.ReadDir(c.dir)
	for _, e := range entries {
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > shellCheckCacheAge {
			_ = os.Remove(filepath.Join(c.dir, e.Name()))
		}
	}
}
