package duplicatefunction

import (
	"fmt"
	"sort"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "duplicate-function",
		Summary:        "a function is defined twice: the last one wins",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(deadcodeDuplicateFunction)
}

// deadcodeDef is a function definition at the top level of a file.
type deadcodeDef struct {
	file *check.ProjectFile
	decl *syntax.FuncDecl
}

// deadcodeLoadOrder returns the functions defined at the top level of a
// file and of the files it sources, transitively, in the order bash
// defines them when it runs the file: those of a sourced file where the
// source is. Definitions inside an if or a function are alternatives or
// nested helpers, not counted. A file already loaded is not loaded again.
func deadcodeLoadOrder(root *check.ProjectFile, calls map[*check.ProjectFile][]check.DeadcodeSourceCall) []deadcodeDef {
	type event struct {
		offset uint
		decl   *syntax.FuncDecl
		file   *check.ProjectFile
	}
	var out []deadcodeDef
	loaded := map[*check.ProjectFile]bool{}
	var load func(f *check.ProjectFile)
	load = func(f *check.ProjectFile) {
		loaded[f] = true
		var events []event
		for _, s := range f.Tree.Stmts {
			if fn, ok := s.Cmd.(*syntax.FuncDecl); ok && fn.Name != nil {
				events = append(events, event{offset: fn.Pos().Offset(), decl: fn})
			}
		}
		for _, c := range calls[f] {
			events = append(events, event{offset: c.Offset, file: c.File})
		}
		sort.SliceStable(events, func(i, j int) bool { return events[i].offset < events[j].offset })
		for _, e := range events {
			switch {
			case e.decl != nil:
				out = append(out, deadcodeDef{f, e.decl})
			case !loaded[e.file]:
				load(e.file)
			}
		}
	}
	load(root)
	return out
}

// deadcodeDuplicateFunction reports a function defined twice where both
// definitions are loaded together: twice at the top level of one file, or
// in two files of which one sources the other, or that a third one
// sources. The later definition, in the order bash loads them (a sourced
// file's where the source is), silently replaces the first. Two
// independent scripts that both define usage are not reported.
func deadcodeDuplicateFunction(p *check.Workspace) {
	if !p.On("duplicate-function") {
		return
	}
	calls := check.DeadcodeSourceCalls(p.Files)
	reported := map[*syntax.FuncDecl]bool{}
	for _, root := range p.Files {
		defs := map[string][]deadcodeDef{}
		var names []string
		for _, d := range deadcodeLoadOrder(root, calls) {
			name := d.decl.Name.Value
			if defs[name] == nil {
				names = append(names, name)
			}
			defs[name] = append(defs[name], d)
		}
		for _, name := range names {
			ds := defs[name]
			first := ds[0]
			for _, d := range ds[1:] {
				if reported[d.decl] {
					continue
				}
				reported[d.decl] = true
				p.Add(d.file, "duplicate-function", int(d.decl.Pos().Line()), int(d.decl.Pos().Col()), 1,
					fmt.Sprintf("%s is already defined at %s:%d: this definition replaces it", name, first.file.File.Path, first.decl.Pos().Line()))
			}
		}
	}
}
