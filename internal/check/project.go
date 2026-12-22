package check

import (
	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/metrics"
)

// projectChecks are the checks that read several scripts at once (a
// function defined in one file and called in another), registered by the
// packages rules/<rule> in their init function.
var projectChecks []func(*Workspace)

// RegisterProjectCheck adds a check that runs once on all the scripts.
func RegisterProjectCheck(check func(*Workspace)) { projectChecks = append(projectChecks, check) }

// Workspace gives a check the scripts of a run, in path order, and collects
// its candidate findings, which Findings then filters like the others.
type Workspace struct {
	Files []*ProjectFile
	s     *Settings
	found []Finding
}

// ProjectFile is one script of a project check.
type ProjectFile struct {
	File *metrics.File
	Src  []byte
	Tree *syntax.File
}

// On reports whether a rule runs.
func (p *Workspace) On(rule string) bool { return p.s == nil || p.s.Enabled(rule) }

// Option returns the value of an Option of a rule, or its default.
func (p *Workspace) Option(rule, key string) string {
	if p.s == nil {
		r, _ := Lookup(rule)
		return r.Options[key]
	}
	return p.s.Option(rule, key)
}

// Add records a candidate at a line of a file, in the function that holds
// it.
func (p *Workspace) Add(f *ProjectFile, rule string, line, col, value int, msg string) {
	p.found = append(p.found, Finding{
		Rule: rule, Location: Location{Path: f.File.Path, Line: line, Col: col},
		Function: f.File.FunctionAt(line).Name, Value: value, Message: msg,
	})
}

// Fix gives the edits that fix the finding added last.
func (p *Workspace) Fix(edits ...Edit) { p.found[len(p.found)-1].Fix = edits }

// AddFile records a candidate about a whole file: line 1, no function.
func (p *Workspace) AddFile(f *ProjectFile, rule string, value int, msg string) {
	p.found = append(p.found, Finding{
		Rule: rule, Location: Location{Path: f.File.Path, Line: 1}, Value: value, Message: msg,
	})
}

// projectFindings runs the project checks on an analysis.
func projectFindings(a *Analysis, s *Settings) []Finding {
	if len(projectChecks) == 0 {
		return nil
	}
	p := &Workspace{s: s}
	for _, file := range a.Files {
		src := a.sources[file.Path]
		p.Files = append(p.Files, &ProjectFile{File: file, Src: src.src, Tree: src.tree})
	}
	for _, check := range projectChecks {
		check(p)
	}
	return p.found
}
