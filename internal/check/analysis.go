package check

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/dup"
	"github.com/XavierChevalier/bashq/internal/embedded"
	"github.com/XavierChevalier/bashq/metrics"
)

// Analysis holds the measures of a set of scripts.
type Analysis struct {
	// Files are the measured scripts, sorted by path.
	Files []*metrics.File
	// Errors are the scripts that could not be read or parsed.
	Errors []FileError
	// Blocks are the duplicated blocks among Files.
	Blocks []dup.Block
	// DuplicatedLines counts, per path, the lines in a duplicated block.
	DuplicatedLines map[string]int
	// sources are, per path, the text and the syntax tree of each file, for
	// the rules that read more than measures (see inspect and workspace).
	sources map[string]source
	// embedded are the snippets of shell code taken from host files, by
	// the path they are analysed under (host#unit).
	embedded map[string]embeddedUnit
}

// source is the text and the syntax tree of a script.
type source struct {
	src  []byte
	tree *syntax.File
}

// FileError is a script that could not be read or parsed.
type FileError struct {
	Path string
	Line int
	Col  int
	Err  error
}

// Analyze reads, parses and measures paths in parallel, then looks for
// duplicated blocks among them (unless dupOpts is nil).
func Analyze(paths []string, dupOpts *dup.Options) *Analysis {
	type parsed struct {
		file *metrics.File
		src  []byte
		tree *syntax.File
		err  *FileError
	}
	// A host file (a workflow, a Dockerfile…) yields one result per
	// snippet of shell code it embeds.
	results := make([][]parsed, len(paths))
	units := make([][]embeddedUnit, len(paths))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range jobs {
				path := paths[i]
				src, err := os.ReadFile(path)
				if err != nil {
					results[i] = []parsed{{err: &FileError{Path: path, Err: err}}}
					continue
				}
				if kind := embedded.Kind(path); kind != "" {
					units[i] = embeddedUnits(path, kind, src)
					for _, u := range units[i] {
						if u.err != nil {
							results[i] = append(results[i], parsed{err: u.err})
							continue
						}
						results[i] = append(results[i], parsed{file: u.file, src: u.src, tree: u.tree})
					}
					continue
				}
				tree, err := metrics.Parse(path, src)
				if err != nil {
					results[i] = []parsed{{err: parseError(path, err)}}
					continue
				}
				results[i] = []parsed{{file: metrics.Measure(path, src, tree), src: src, tree: tree}}
			}
		})
	}
	for i := range paths {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	a := &Analysis{sources: map[string]source{}, embedded: map[string]embeddedUnit{}}
	for _, us := range units {
		for _, u := range us {
			if u.err == nil {
				a.embedded[u.file.Path] = u
			}
		}
	}
	var sources []dup.Source
	for _, r := range slices.Concat(results...) {
		if r.err != nil {
			a.Errors = append(a.Errors, *r.err)
			continue
		}
		a.Files = append(a.Files, r.file)
		a.sources[r.file.Path] = source{src: r.src, tree: r.tree}
		sources = append(sources, dup.Source{Path: r.file.Path, Tree: r.tree})
	}
	// Snippets are named host#unit: keep the files in path order for File.
	sort.SliceStable(a.Files, func(i, j int) bool { return a.Files[i].Path < a.Files[j].Path })
	if dupOpts != nil {
		a.Blocks = dup.Find(sources, *dupOpts)
	}
	a.DuplicatedLines = dup.DuplicatedLines(a.Blocks)
	return a
}

func parseError(path string, err error) *FileError {
	fe := &FileError{Path: path, Err: err}
	var pe syntax.ParseError
	if errors.As(err, &pe) {
		fe.Line, fe.Col, fe.Err = int(pe.Pos.Line()), int(pe.Pos.Col()), errors.New(pe.Text)
	}
	var le syntax.LangError
	if errors.As(err, &le) {
		// Its message starts with the position, which the finding has.
		msg := le.Error()
		if _, rest, ok := strings.Cut(msg, fmt.Sprintf("%d:%d: ", le.Pos.Line(), le.Pos.Col())); ok {
			msg = rest
		}
		fe.Line, fe.Col, fe.Err = int(le.Pos.Line()), int(le.Pos.Col()), errors.New(msg)
	}
	return fe
}

// File returns the measures of path, or nil.
func (a *Analysis) File(path string) *metrics.File {
	i := sort.Search(len(a.Files), func(i int) bool { return a.Files[i].Path >= path })
	if i < len(a.Files) && a.Files[i].Path == path {
		return a.Files[i]
	}
	return nil
}

// Location is a place in a script.
type Location struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Col     int    `json:"col,omitempty"`
	EndLine int    `json:"end_line,omitempty"`
}

// Edit replaces the bytes [Start, End) of a file with Text.
type Edit struct {
	Start, End int
	Text       string
}

// Finding is one problem reported by a rule.
type Finding struct {
	// Rule is the rule name; for ShellCheck, the code (SC2086).
	Rule string `json:"rule"`
	Location
	// Function is the function the finding is in (metrics.TopLevel outside
	// functions, "" for a whole file). The baseline keys on it rather than
	// on lines, so it survives edits elsewhere in the file.
	Function string `json:"function,omitempty"`
	// Value is the measure (Measure rules, and the width of a line for
	// line-length); 1 for other Count rules.
	Value int `json:"value"`
	// Max is the threshold Value went over (rules with a max).
	Max      int    `json:"max,omitempty"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	// Related is the other copy of a duplicated block.
	Related *Location `json:"related,omitempty"`
	// Allowed is the value or count the baseline tolerates, when the
	// baseline has a row for this finding that it exceeds.
	Allowed int `json:"allowed,omitempty"`
	// Fix is what bashq fix does about it: edits that leave the script do
	// what it did. Empty when that takes someone to decide.
	Fix []Edit `json:"-"`
}

// Findings applies the rules to an analysis. ShellCheck findings are added
// separately (see ShellCheckFindings).
func (a *Analysis) Findings(s *Settings) []Finding {
	var out []Finding
	add := func(f Finding) {
		if !s.Enabled(f.Rule) {
			return
		}
		r, _ := Lookup(f.Rule)
		if f.Severity == "" {
			f.Severity = r.Severity
		}
		if f.Value == 0 {
			f.Value = 1
		}
		out = append(out, f)
	}
	over := func(rule string, value int) bool {
		return s.Enabled(rule) && value > s.Max(rule)
	}

	candidates := a.inspectAll(s)
	for _, f := range projectFindings(a, s) {
		candidates[f.Path] = append(candidates[f.Path], f)
	}
	for _, e := range a.Errors {
		add(Finding{Rule: "parse-error", Location: Location{Path: e.Path, Line: max(e.Line, 1), Col: e.Col}, Message: e.Err.Error()})
	}
	for _, file := range a.Files {
		for _, f := range candidates[file.Path] {
			if r, _ := Lookup(f.Rule); r.DefaultMax > 0 {
				if !over(f.Rule, f.Value) {
					continue
				}
				f.Max = s.Max(f.Rule)
				f.Message += fmt.Sprintf(" (max %d)", f.Max)
			}
			add(f)
		}
	}
	for _, b := range a.Blocks {
		fn := ""
		if file := a.File(b.Second.Path); file != nil {
			fn = file.FunctionAt(b.Second.StartLine).Name
		}
		add(Finding{
			Rule:     "duplication",
			Location: Location{Path: b.Second.Path, Line: b.Second.StartLine, EndLine: b.Second.EndLine},
			Function: fn,
			Message: fmt.Sprintf("%d lines duplicate %s:%d-%d",
				b.Second.Lines(), b.First.Path, b.First.StartLine, b.First.EndLine),
			Related: &Location{Path: b.First.Path, Line: b.First.StartLine, EndLine: b.First.EndLine},
		})
	}
	out = a.toHosts(out)
	Sort(out)
	return out
}

// inspectAll inspects every file, in parallel.
func (a *Analysis) inspectAll(s *Settings) map[string][]Finding {
	out := make([][]Finding, len(a.Files))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range jobs {
				file := a.Files[i]
				src := a.sources[file.Path]
				out[i] = inspect(file, src.src, src.tree, s)
			}
		})
	}
	for i := range a.Files {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	byPath := map[string][]Finding{}
	for i, file := range a.Files {
		byPath[file.Path] = out[i]
	}
	return byPath
}

// Sort orders findings by path, line, then rule.
func Sort(findings []Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		x, y := findings[i], findings[j]
		if x.Path != y.Path {
			return x.Path < y.Path
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		return x.Rule < y.Rule
	})
}
