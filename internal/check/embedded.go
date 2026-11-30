package check

import (
	"regexp"
	"strconv"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/embedded"
	"github.com/XavierChevalier/bashq/metrics"
)

// embeddedUnit is a snippet of shell code taken from a host file (a
// workflow, a Dockerfile…), analysed as a script under the path host#unit.
// Its source keeps the lines of the host, so its positions are the host's;
// toHosts puts the host path, the columns and the function names back on
// its findings.
type embeddedUnit struct {
	host    string
	snippet embedded.Snippet
	file    *metrics.File
	src     []byte
	tree    *syntax.File
	err     *FileError
}

// embeddedSeparator joins a host path and a unit in the path a snippet is
// analysed under: .github/workflows/ci.yml#jobs.test.steps[build].
const embeddedSeparator = "#"

// embeddedUnits extracts and parses the snippets of a host file. A host
// that cannot be read (a YAML error) or a snippet that is not valid bash
// is a unit with an error, reported as a parse-error at the host path.
func embeddedUnits(host, kind string, src []byte) []embeddedUnit {
	snippets, err := embedded.Extract(kind, src)
	if err != nil {
		return []embeddedUnit{{host: host, err: embeddedHostError(host, err)}}
	}
	var out []embeddedUnit
	for _, s := range snippets {
		if len(s.Lines) == 0 {
			continue // RUN <<EOF with an empty body
		}
		path := host + embeddedSeparator + s.Unit
		code := s.Source()
		tree, err := metrics.Parse(path, code)
		if err != nil {
			fe := parseError(host, err)
			fe.Col += s.ColOffset(fe.Line)
			out = append(out, embeddedUnit{host: host, snippet: s, err: fe})
			continue
		}
		file := metrics.Measure(path, code, tree)
		// Its lines are the snippet's, not the blank lines before it.
		file.Lines = len(s.Lines)
		file.TopLevel.Line, file.TopLevel.Lines = s.Lines[0].Host, len(s.Lines)
		out = append(out, embeddedUnit{host: host, snippet: s, file: file, src: code, tree: tree})
	}
	return out
}

var yamlLine = regexp.MustCompile(`line (\d+)`)

// embeddedHostError is the error of a host file bashq cannot read, at the
// line its parser gives.
func embeddedHostError(host string, err error) *FileError {
	fe := &FileError{Path: host, Err: err}
	if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
		fe.Line, _ = strconv.Atoi(m[1])
	}
	return fe
}

// embeddedSkipped are the rules that do not apply to a snippet: they are
// about a whole file (its length, header, name, mode, shebang, last line),
// about how a script starts (strict mode: CI runners start bash with -e and
// pipefail; a main function, a usage), about libraries, or about the layout
// of the text, which follows the host's conventions (YAML indentation,
// Dockerfile continuations), not a script's.
var embeddedSkipped = map[string]bool{
	"strict-mode": true, "file-length": true, "functions-per-file": true, "file-comment": true,
	"file-extension": true, "shebang-style": true, "setuid": true, "main-function": true,
	"final-newline": true, "missing-usage": true, "library-side-effects": true, "exit-in-library": true,
	"formatting": true, "indentation": true, "line-length": true, "trailing-whitespace": true,
	"functions-first": true, "global-variables": true, "missing-readonly": true,
	"duplicate-function": true, "then-do-same-line": true,
}

// toHosts drops the findings of the rules that do not apply to snippets,
// and gives the others the host path, the host column, and a function name
// stable in the host: the unit for the code outside functions and for the
// whole snippet, unit/name for a function it declares.
func (a *Analysis) toHosts(findings []Finding) []Finding {
	if len(a.embedded) == 0 {
		return findings
	}
	kept := findings[:0]
	for _, f := range findings {
		u, ok := a.embedded[f.Path]
		if ok && embeddedSkipped[f.Rule] {
			continue
		}
		if ok {
			f.Path = u.host
			if f.Col > 0 {
				f.Col += u.snippet.ColOffset(f.Line)
			}
			switch f.Function {
			case "", metrics.TopLevel:
				f.Function = u.snippet.Unit
			default:
				f.Function = u.snippet.Unit + "/" + f.Function
			}
		}
		if f.Related != nil {
			if r, ok := a.embedded[f.Related.Path]; ok {
				f.Related.Path = r.host
			}
		}
		kept = append(kept, f)
	}
	return kept
}
