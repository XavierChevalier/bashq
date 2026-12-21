package check

import (
	"bytes"
	"cmp"
	"os"
	"slices"
	"sort"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// FixReport is the outcome of Fix.
type FixReport struct {
	// Fixed counts the findings fixed, per rule.
	Fixed map[string]int
	// Files are the files changed, sorted.
	Files []string
	// Refused are the files whose fixed text bash could not parse: they are
	// left as they were.
	Refused []string
}

// fixPasses bounds the runs of Fix. Two edits of the same place take two
// passes, and a fix may make room for another.
const fixPasses = 10

// Fix applies the edits of the findings that have some, to the scripts
// themselves, until none is left. The findings a comment turns off are left
// alone; the baseline is not read. ShellCheck does not run.
func Fix(opts Options) (*FixReport, error) {
	cfg := *opts.Config
	cfg.ShellCheck.Enabled = "never"
	opts.Config, opts.Baseline = &cfg, ""
	out := &FixReport{Fixed: map[string]int{}}
	changed, refused := map[string]bool{}, map[string]bool{}
	for range fixPasses {
		r, err := Run(opts)
		if err != nil {
			return nil, err
		}
		byPath := map[string][]Finding{}
		for _, f := range r.All {
			// Not the hosts of embedded shell: the edits are the snippets'.
			if len(f.Fix) > 0 && !refused[f.Path] && r.Analysis.File(f.Path) != nil {
				byPath[f.Path] = append(byPath[f.Path], f)
			}
		}
		if len(byPath) == 0 {
			break
		}
		for path, findings := range byPath {
			src := r.Analysis.sources[path].src
			fixed, applied := applyFixes(src, findings)
			if _, err := syntax.NewParser().Parse(bytes.NewReader(fixed), path); err != nil {
				refused[path] = true
				continue
			}
			if err := os.WriteFile(path, fixed, 0o644); err != nil { // an existing file keeps its mode
				return nil, err
			}
			changed[path] = true
			for _, f := range applied {
				out.Fixed[f.Rule]++
			}
		}
	}
	for p := range changed {
		out.Files = append(out.Files, p)
	}
	for p := range refused {
		out.Refused = append(out.Refused, p)
	}
	sort.Strings(out.Files)
	sort.Strings(out.Refused)
	return out, nil
}

// applyFixes returns the text with the edits of the findings, and the
// findings it applied: all the edits of one or none, and none that touches an
// edit already taken.
func applyFixes(src []byte, findings []Finding) ([]byte, []Finding) {
	var edits []Edit
	var applied []Finding
	free := func(e Edit) bool {
		return !slices.ContainsFunc(edits, func(x Edit) bool { return e.Start <= x.End && x.Start <= e.End })
	}
	for _, f := range findings {
		if slices.ContainsFunc(f.Fix, func(e Edit) bool { return !free(e) }) {
			continue
		}
		edits = append(edits, f.Fix...)
		applied = append(applied, f)
	}
	slices.SortFunc(edits, func(x, y Edit) int { return cmp.Compare(x.Start, y.Start) })
	var out bytes.Buffer
	at := 0
	for _, e := range edits {
		out.Write(src[at:e.Start])
		out.WriteString(e.Text)
		at = e.End
	}
	out.Write(src[at:])
	return out.Bytes(), applied
}

// Holds reports whether a text stands at a position of a source. The
// positions the parser gives inside `…` are off after a \: a rule checks one
// there before it builds an Edit on it.
func Holds(src []byte, pos syntax.Pos, text string) bool {
	return int(pos.Offset()) <= len(src) && bytes.HasPrefix(src[pos.Offset():], []byte(text))
}

// withoutRule is the edit that takes a rule out of a directive: out of its
// list, or the whole comment when it names no other, with its line when
// nothing else is on it. offset is where the line of the directive starts.
func (d *Directive) withoutRule(rule, line string, offset int) []Edit {
	hash := directiveRe.FindStringIndex(line)
	if hash == nil {
		return nil
	}
	start := hash[0] + strings.IndexByte(line[hash[0]:], '#')
	if len(d.Rules) > 1 {
		from := start + strings.Index(line[start:], "bashq-")
		from += strings.IndexAny(line[from:], " \t") + 1
		to := from + strings.Index(line[from:], " -- ")
		if to < from {
			return nil
		}
		left := slices.DeleteFunc(splitRules(line[from:to]), func(r string) bool { return r == rule })
		return []Edit{{offset + from, offset + to, strings.Join(left, ", ")}}
	}
	if before := strings.TrimRight(line[:start], " \t"); before != "" {
		return []Edit{{offset + len(before), offset + len(line), ""}}
	}
	return []Edit{{offset, offset + len(line) + 1, ""}}
}
