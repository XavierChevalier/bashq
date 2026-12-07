package unusedfunction

import (
	"fmt"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "unused-function",
		Summary:        "a function is never called, in any file",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(deadcodeUnusedFunction)
}

// deadcodeToken splits literal text into the words that could name a
// function.
var deadcodeToken = regexp.MustCompile(`[^\s'"$;|&(){}<>=,` + "`" + `]+`)

// deadcodeHooks are functions bash itself calls.
var deadcodeHooks = map[string]bool{"command_not_found_handle": true}

// deadcodeBashxRuns reports whether bashx runs a function of a file
// itself: in a bashx test file (*.test.sh), a case (test_*) or a hook
// (before_all, before_each, after_each).
func deadcodeBashxRuns(name, file string) bool {
	return strings.HasSuffix(file, ".test.sh") && (strings.HasPrefix(name, "test_") || check.ReadonlyInFunctionHooks[name])
}

// deadcodeDynamic reports whether a file runs a command whose name is
// built at run time ("$cmd", $1, "${prefix}_run", eval "$x"): it may call
// any function.
func deadcodeDynamic(f *check.ProjectFile) bool {
	dynamic := false
	syntax.Walk(f.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return !dynamic
		}
		name, ok := check.Static(c.Args[0])
		if !ok {
			dynamic = true
		}
		if name == "eval" {
			for _, w := range c.Args[1:] {
				if _, ok := check.Static(w); !ok {
					dynamic = true
				}
			}
		}
		return !dynamic
	})
	return dynamic
}

// deadcodeUnusedFunction reports the functions no file of the project
// names. Any word of the code that names the function counts as a use,
// not only a call: a callback (retry deploy_host), a trap string, complete
// -F, export -f, xargs f… A use inside the function itself (recursion)
// does not. The rule stays silent:
//   - on the files where a command name is built at run time ("$cmd",
//     "${prefix}_run", eval "$x"), and on the files they source;
//   - on libraries (no shebang) that no file of the project sources: their
//     functions are for scripts bashq does not see.
//
// The cases and hooks of a bashx test file are not reported: bashx runs
// them.
func deadcodeUnusedFunction(p *check.Workspace) {
	if !p.On("unused-function") {
		return
	}
	silent := map[*check.ProjectFile]bool{}
	sourced := map[*check.ProjectFile]bool{}
	for _, group := range check.DeadcodeGroups(p.Files) {
		for _, g := range group[1:] {
			sourced[g] = true
		}
		if deadcodeDynamic(group[0]) {
			for _, g := range group {
				silent[g] = true
			}
		}
	}
	type def struct {
		file *check.ProjectFile
		decl *syntax.FuncDecl
	}
	var defs []def
	names := map[string]bool{}
	for _, f := range p.Files {
		script := strings.HasPrefix(string(f.Src), "#!")
		if silent[f] || (!script && !sourced[f]) {
			continue
		}
		for _, fn := range check.FuncDecls(f.Tree) {
			if fn.Name != nil && !deadcodeHooks[fn.Name.Value] && !deadcodeBashxRuns(fn.Name.Value, f.File.Path) {
				defs = append(defs, def{f, fn})
				names[fn.Name.Value] = true
			}
		}
	}
	// uses[name] lists where the name appears: file and offset.
	type use struct {
		file   *check.ProjectFile
		offset uint
	}
	uses := map[string][]use{}
	for _, f := range p.Files {
		record := func(text string, pos syntax.Pos) {
			for _, tok := range deadcodeToken.FindAllString(text, -1) {
				if names[tok] {
					uses[tok] = append(uses[tok], use{f, pos.Offset()})
				}
			}
		}
		syntax.Walk(f.Tree, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.Lit:
				record(c.Value, c.Pos())
			case *syntax.SglQuoted:
				record(c.Value, c.Pos())
			}
			return true
		})
	}
	for _, d := range defs {
		name := d.decl.Name.Value
		used := false
		for _, u := range uses[name] {
			inside := u.file == d.file && d.decl.Pos().Offset() <= u.offset && u.offset < d.decl.End().Offset()
			if !inside {
				used = true
				break
			}
		}
		if !used {
			p.Add(d.file, "unused-function", int(d.decl.Pos().Line()), int(d.decl.Pos().Col()), 1,
				fmt.Sprintf("%s is never called, in any file: remove it", name))
		}
	}
}
