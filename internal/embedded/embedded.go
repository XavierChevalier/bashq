// Package embedded extracts the shell code embedded in other files: the
// run steps of GitHub Actions, the scripts of GitLab CI, the RUN
// instructions of Dockerfiles and the recipes of Makefiles.
//
// Each piece of code is a Snippet: its lines, with the line and column of
// the host file they come from. Snippet.Source turns it into a script whose
// line n is line n of the host file, so that every position bashq computes
// on it is already a position in the host.
package embedded

import (
	"path/filepath"
	"strings"
)

// Kinds of host files.
const (
	GitHub     = "github"
	GitLab     = "gitlab"
	Dockerfile = "dockerfile"
	Makefile   = "makefile"
)

// Kind returns the kind of host file path is, or "" when it is not one.
func Kind(path string) string {
	slash := filepath.ToSlash(path)
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	switch {
	case base == "action.yml" || base == "action.yaml":
		return GitHub
	case (ext == ".yml" || ext == ".yaml") && (strings.HasSuffix(filepath.ToSlash(filepath.Dir(slash)), ".github/workflows") || filepath.ToSlash(filepath.Dir(slash)) == ".github/workflows"):
		return GitHub
	case base == ".gitlab-ci.yml" || strings.HasSuffix(base, ".gitlab-ci.yml"):
		return GitLab
	case base == "Dockerfile" || base == "Containerfile" || strings.HasPrefix(base, "Dockerfile.") || strings.HasSuffix(base, ".Dockerfile"):
		return Dockerfile
	case base == "Makefile" || base == "makefile" || base == "GNUmakefile" || ext == ".mk":
		return Makefile
	}
	return ""
}

// Snippet is one piece of shell code in a host file.
type Snippet struct {
	// Unit names the snippet in its host, stably across edits elsewhere in
	// the file: jobs.test.steps[build], test.script, build/RUN#2, install.
	Unit  string
	Lines []Line
}

// Line is one line of a snippet.
type Line struct {
	// Host is the line of the host file it comes from, from 1.
	Host int
	// Col is the column of the host file where Text starts, from 1.
	Col  int
	Text string
}

// Source returns the snippet as a script whose line n is line n of the host
// file: blank lines before and between its lines, up to its last one. Two
// lines on the same host line (a flow list, [a, b]) are joined with "; ";
// a line that would go back up is put on the next free line.
func (s Snippet) Source() []byte {
	var out []string
	for _, l := range s.Lines {
		switch {
		case l.Host > len(out):
			for len(out) < l.Host-1 {
				out = append(out, "")
			}
			out = append(out, l.Text)
		case l.Host == len(out) && strings.TrimSpace(out[len(out)-1]) != "":
			out[len(out)-1] += "; " + l.Text
		default:
			out = append(out, l.Text)
		}
	}
	return []byte(strings.Join(out, "\n") + "\n")
}

// ColOffset returns what to add to a column of the snippet's Source on
// line to get the column in the host file.
func (s Snippet) ColOffset(line int) int {
	for _, l := range s.Lines {
		if l.Host == line {
			return l.Col - 1
		}
	}
	return 0
}

// Extract returns the shell snippets of a host file of the given kind. A
// snippet in another language (a pwsh step, a SHELL ["cmd"] Dockerfile) is
// left out.
func Extract(kind string, src []byte) ([]Snippet, error) {
	switch kind {
	case GitHub:
		return github(src)
	case GitLab:
		return gitlab(src)
	case Dockerfile:
		return dockerfile(src)
	case Makefile:
		return makefile(src)
	}
	return nil, nil
}

// placeholder returns an expansion as long as n characters (at least 4):
// ${__…}. It stands for a value the host fills in before the shell runs
// (${{ github.sha }}, $(VERSION)), keeps the columns after it, and is not a
// literal, so no rule reads it as a hard-coded value.
func placeholder(n int) string {
	if n < 4 {
		n = 4
	}
	return "${" + strings.Repeat("_", n-3) + "}"
}
