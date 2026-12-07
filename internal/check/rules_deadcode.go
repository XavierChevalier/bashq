package check

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	registerProjectCheck(deadcodeDuplicateFunction)
	registerProjectCheck(deadcodeIdenticalFunctions)
	registerProjectCheck(deadcodeUnusedFunction)
	registerProjectCheck(deadcodeArgumentCount)
}

// deadcodeParams is how a function reads its positional parameters.
type deadcodeParams struct {
	// variadic: it reads $@, $*, $#, ${!i}, or shifts, sets or parses them
	// (shift, set, getopts): it takes any number of arguments.
	variadic bool
	// highest is the highest $N it reads, in any form.
	highest int
	// required is the highest $N it reads plainly: not in a test, with no
	// default (${N:-}), not its length (${#N}).
	required int
}

// deadcodeReadParams reads the parameters of a function, outside the
// functions it declares. defined are the functions of the project: a
// parameter passed whole to one of them ("$4") is that function's to
// require or not.
func deadcodeReadParams(fn *syntax.FuncDecl, defined map[string]bool) deadcodeParams {
	var p deadcodeParams
	tested := map[*syntax.ParamExp]bool{}
	optional := map[int]bool{}
	var plain []int
	walkBody(fn, false, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.TestClause:
			syntax.Walk(c, func(n syntax.Node) bool {
				if pe, ok := n.(*syntax.ParamExp); ok {
					tested[pe] = true
				}
				return true
			})
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				return true
			}
			switch name, _ := static(c.Args[0]); name {
			case "shift", "set", "getopts", "eval":
				// eval reads parameters inside strings: eval "$1=\$2".
				p.variadic = true
			default:
				if defined[name] {
					for _, w := range c.Args[1:] {
						if k := deadcodeWholeParam(w); k > 0 {
							optional[k] = true
						}
					}
				}
			case "[", "test":
				for _, w := range c.Args[1:] {
					syntax.Walk(w, func(n syntax.Node) bool {
						if pe, ok := n.(*syntax.ParamExp); ok {
							tested[pe] = true
						}
						return true
					})
				}
			}
		case *syntax.ParamExp:
			if c.Param == nil {
				return true
			}
			switch v := c.Param.Value; v {
			case "@", "*", "#":
				p.variadic = true
			default:
				k, err := strconv.Atoi(v)
				if err != nil || k == 0 {
					if c.Excl {
						p.variadic = true // ${!i}
					}
					return true
				}
				if c.Excl {
					p.variadic = true
				}
				p.highest = max(p.highest, k)
				if tested[c] || c.Exp != nil || c.Length || c.Repl != nil || c.Slice != nil || c.Index != nil {
					optional[k] = true
				} else {
					plain = append(plain, k)
				}
			}
		}
		return true
	})
	// A parameter tested or defaulted anywhere is optional everywhere:
	// if [[ -n $2 ]]; then echo "$2"; fi.
	for _, k := range plain {
		if !optional[k] {
			p.required = max(p.required, k)
		}
	}
	return p
}

// deadcodeWholeParam returns N when a word is "$N" or $N alone, 0 otherwise.
func deadcodeWholeParam(w *syntax.Word) int {
	if len(w.Parts) != 1 {
		return 0
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok && len(dq.Parts) == 1 {
		part = dq.Parts[0]
	}
	pe, ok := part.(*syntax.ParamExp)
	if !ok || pe.Param == nil || pe.Exp != nil || pe.Length || pe.Index != nil || pe.Slice != nil || pe.Repl != nil {
		return 0
	}
	k, _ := strconv.Atoi(pe.Param.Value)
	return k
}

// deadcodeArgs counts the arguments of a call: least, the words that are
// one argument for sure (literal, or double-quoted); most, all the words,
// or -1 when one may expand to several (unquoted $x, "${a[@]}", a glob).
func deadcodeArgs(words []*syntax.Word) (least, most int) {
	countable := true
	for _, w := range words {
		if deadcodeOneArg(w) {
			least++
		} else {
			countable = false
		}
	}
	if !countable {
		return least, -1
	}
	return least, least
}

// deadcodeOneArg reports whether a word is exactly one argument: no
// unquoted expansion, no glob, no "$@" nor "${a[@]}".
func deadcodeOneArg(w *syntax.Word) bool {
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			if strings.ContainsAny(p.Value, "*?[") {
				return false
			}
		case *syntax.SglQuoted:
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if pe, ok := inner.(*syntax.ParamExp); ok {
					if pe.Param != nil && (pe.Param.Value == "@" || pe.Param.Value == "*") {
						return false
					}
					if pe.Index != nil {
						return false // "${a[@]}"
					}
				}
			}
		default:
			return false
		}
	}
	return true
}

// deadcodeArgumentCount reports calls that pass more arguments than the
// function reads, or fewer than it needs. Only functions with a fixed
// number of arguments are checked (no $@, $*, $#, shift, set, getopts),
// defined once among the files loaded with the call, and only the calls
// by name whose arguments can be counted for sure.
func deadcodeArgumentCount(p *workspace) {
	if !p.on("argument-count-mismatch") {
		return
	}
	type call struct {
		file        *ProjectFile
		expr        *syntax.CallExpr
		fn          *syntax.FuncDecl
		least, most int
	}
	var calls []call
	seen := map[*syntax.CallExpr]bool{}
	for _, group := range deadcodeGroups(p.Files) {
		caller := group[0]
		defs := map[string][]*syntax.FuncDecl{}
		for _, f := range group {
			for _, fn := range funcDecls(f.Tree) {
				if fn.Name != nil {
					defs[fn.Name.Value] = append(defs[fn.Name.Value], fn)
				}
			}
		}
		syntax.Walk(caller.Tree, func(n syntax.Node) bool {
			c, ok := n.(*syntax.CallExpr)
			if !ok || len(c.Args) == 0 || seen[c] {
				return true
			}
			name, _ := static(c.Args[0])
			if ds := defs[name]; len(ds) == 1 {
				seen[c] = true
				least, most := deadcodeArgs(c.Args[1:])
				calls = append(calls, call{caller, c, ds[0], least, most})
			}
			return true
		})
	}
	// given is, per function, the most arguments a call may pass: a
	// parameter some call passes is optional for the others (usage 1, and
	// usage alone).
	given := map[*syntax.FuncDecl]int{}
	for _, c := range calls {
		n := c.most
		if n < 0 {
			n = int(^uint(0) >> 1)
		}
		given[c.fn] = max(given[c.fn], n)
	}
	defined := map[string]bool{}
	for _, f := range p.Files {
		for _, fn := range funcDecls(f.Tree) {
			if fn.Name != nil {
				defined[fn.Name.Value] = true
			}
		}
	}
	params := map[*syntax.FuncDecl]deadcodeParams{}
	for _, c := range calls {
		pp, ok := params[c.fn]
		if !ok {
			pp = deadcodeReadParams(c.fn, defined)
			params[c.fn] = pp
		}
		if pp.variadic {
			continue
		}
		name := c.fn.Name.Value
		var msg string
		switch {
		case c.least > pp.highest && pp.highest == 0:
			msg = fmt.Sprintf("%s is called with %d arguments but reads none: remove them, or use them", name, c.least)
		case c.least > pp.highest:
			msg = fmt.Sprintf("%s is called with %d arguments but reads only up to $%d: remove the extra ones, or use them", name, c.least, pp.highest)
		case c.most >= 0 && c.most < pp.required && given[c.fn] < pp.required:
			msg = fmt.Sprintf("%s reads $%d but is called with %d arguments: pass them all, or give $%d a default", name, pp.required, c.most, pp.required)
		default:
			continue
		}
		p.add(c.file, "argument-count-mismatch", int(c.expr.Pos().Line()), int(c.expr.Pos().Col()), 1, msg)
	}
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
	return strings.HasSuffix(file, ".test.sh") && (strings.HasPrefix(name, "test_") || readonlyInFunctionHooks[name])
}

// deadcodeDynamic reports whether a file runs a command whose name is
// built at run time ("$cmd", $1, "${prefix}_run", eval "$x"): it may call
// any function.
func deadcodeDynamic(f *ProjectFile) bool {
	dynamic := false
	syntax.Walk(f.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return !dynamic
		}
		name, ok := static(c.Args[0])
		if !ok {
			dynamic = true
		}
		if name == "eval" {
			for _, w := range c.Args[1:] {
				if _, ok := static(w); !ok {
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
func deadcodeUnusedFunction(p *workspace) {
	if !p.on("unused-function") {
		return
	}
	silent := map[*ProjectFile]bool{}
	sourced := map[*ProjectFile]bool{}
	for _, group := range deadcodeGroups(p.Files) {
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
		file *ProjectFile
		decl *syntax.FuncDecl
	}
	var defs []def
	names := map[string]bool{}
	for _, f := range p.Files {
		script := strings.HasPrefix(string(f.Src), "#!")
		if silent[f] || (!script && !sourced[f]) {
			continue
		}
		for _, fn := range funcDecls(f.Tree) {
			if fn.Name != nil && !deadcodeHooks[fn.Name.Value] && !deadcodeBashxRuns(fn.Name.Value, f.File.Path) {
				defs = append(defs, def{f, fn})
				names[fn.Name.Value] = true
			}
		}
	}
	// uses[name] lists where the name appears: file and offset.
	type use struct {
		file   *ProjectFile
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
			p.add(d.file, "unused-function", int(d.decl.Pos().Line()), int(d.decl.Pos().Col()), 1,
				fmt.Sprintf("%s is never called, in any file: remove it", name))
		}
	}
}

// deadcodeMinCommands is the smallest body identical-functions compares:
// two one-line wrappers alike are no copy worth a library.
const deadcodeMinCommands = 3

// deadcodeIdenticalFunctions reports a function whose body is the same as
// an earlier one's, printed canonically (formatting does not matter;
// quoting and comments do), in any file of the project. Bodies under three
// commands are not compared.
func deadcodeIdenticalFunctions(p *workspace) {
	if !p.on("identical-functions") {
		return
	}
	type first struct {
		file *ProjectFile
		decl *syntax.FuncDecl
	}
	seen := map[string]first{}
	printer := syntax.NewPrinter()
	for _, f := range p.Files {
		for _, fn := range funcDecls(f.Tree) {
			if fn.Name == nil || deadcodeCommands(fn.Body) < deadcodeMinCommands {
				continue
			}
			// One statement per line: { a; b; } and a block over two
			// lines are the same body.
			var b strings.Builder
			if _, sub := fn.Body.Cmd.(*syntax.Subshell); sub {
				b.WriteString("( subshell )\n")
			}
			for _, s := range deadcodeBody(fn) {
				if err := printer.Print(&b, s); err != nil {
					continue
				}
				b.WriteString("\n")
			}
			key := b.String()
			if prev, ok := seen[key]; ok {
				if prev.file == f && prev.decl.Name.Value == fn.Name.Value {
					continue // a redefinition: duplicate-function reports it
				}
				p.add(f, "identical-functions", int(fn.Pos().Line()), int(fn.Pos().Col()), 1,
					fmt.Sprintf("%s has the same body as %s at %s:%d: keep one, in a library both source", fn.Name.Value, prev.decl.Name.Value, prev.file.File.Path, prev.decl.Pos().Line()))
				continue
			}
			seen[key] = first{f, fn}
		}
	}
}

// deadcodeCommands counts the statements of a node, nested ones included.
func deadcodeCommands(n syntax.Node) int {
	count := 0
	syntax.Walk(n, func(n syntax.Node) bool {
		if s, ok := n.(*syntax.Stmt); ok {
			if _, block := s.Cmd.(*syntax.Block); !block {
				count++
			}
		}
		return true
	})
	return count
}

// deadcodeDef is a function definition at the top level of a file.
type deadcodeDef struct {
	file *ProjectFile
	decl *syntax.FuncDecl
}

// deadcodeSourceCall is a source x or . x that loads a file of the
// project, at its offset in the file that runs it.
type deadcodeSourceCall struct {
	offset uint
	file   *ProjectFile
}

// deadcodeSourceCalls returns, for every file, the source x and . x it runs
// that load files of the project, in source order, matched on the literal
// end of the path ("${dir}/lib/log.sh" matches lib/log.sh). When several
// files match and one is at that path beside the file, it is that one.
func deadcodeSourceCalls(files []*ProjectFile) map[*ProjectFile][]deadcodeSourceCall {
	out := map[*ProjectFile][]deadcodeSourceCall{}
	for _, f := range files {
		syntax.Walk(f.Tree, func(n syntax.Node) bool {
			c, ok := n.(*syntax.CallExpr)
			if !ok || len(c.Args) < 2 {
				return true
			}
			if name, _ := static(c.Args[0]); name != "source" && name != "." {
				return true
			}
			suffix := strings.TrimLeft(strings.TrimPrefix(deadcodeLiteralSuffix(c.Args[1]), "./"), "/")
			if suffix == "" || strings.HasSuffix(suffix, "/") {
				return true
			}
			var matches, besides []*ProjectFile
			beside := path.Join(path.Dir(filepath.ToSlash(f.File.Path)), suffix)
			for _, g := range files {
				p := filepath.ToSlash(g.File.Path)
				if g != f && (p == suffix || strings.HasSuffix(p, "/"+suffix)) {
					matches = append(matches, g)
					if p == beside {
						besides = append(besides, g)
					}
				}
			}
			// Two tools that each have their lib/log.sh: each sources the
			// one beside it.
			if len(besides) > 0 {
				matches = besides
			}
			for _, g := range matches {
				out[f] = append(out[f], deadcodeSourceCall{c.Pos().Offset(), g})
			}
			return true
		})
	}
	return out
}

// deadcodeSourced returns, for every file, the files of the project it
// sources.
func deadcodeSourced(files []*ProjectFile) map[*ProjectFile][]*ProjectFile {
	out := map[*ProjectFile][]*ProjectFile{}
	for f, calls := range deadcodeSourceCalls(files) {
		for _, c := range calls {
			out[f] = append(out[f], c.file)
		}
	}
	return out
}

// deadcodeLoadOrder returns the functions defined at the top level of a
// file and of the files it sources, transitively, in the order bash
// defines them when it runs the file: those of a sourced file where the
// source is. Definitions inside an if or a function are alternatives or
// nested helpers, not counted. A file already loaded is not loaded again.
func deadcodeLoadOrder(root *ProjectFile, calls map[*ProjectFile][]deadcodeSourceCall) []deadcodeDef {
	type event struct {
		offset uint
		decl   *syntax.FuncDecl
		file   *ProjectFile
	}
	var out []deadcodeDef
	loaded := map[*ProjectFile]bool{}
	var load func(f *ProjectFile)
	load = func(f *ProjectFile) {
		loaded[f] = true
		var events []event
		for _, s := range f.Tree.Stmts {
			if fn, ok := s.Cmd.(*syntax.FuncDecl); ok && fn.Name != nil {
				events = append(events, event{offset: fn.Pos().Offset(), decl: fn})
			}
		}
		for _, c := range calls[f] {
			events = append(events, event{offset: c.offset, file: c.file})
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

// deadcodeLiteralSuffix returns the literal text a word ends with, after
// its last expansion: "${dir}/lib.sh" ends with /lib.sh.
func deadcodeLiteralSuffix(w *syntax.Word) string {
	var b strings.Builder
	var lit func(parts []syntax.WordPart)
	lit = func(parts []syntax.WordPart) {
		for _, part := range parts {
			switch p := part.(type) {
			case *syntax.Lit:
				b.WriteString(p.Value)
			case *syntax.SglQuoted:
				b.WriteString(p.Value)
			case *syntax.DblQuoted:
				lit(p.Parts)
			default:
				b.Reset()
			}
		}
	}
	lit(w.Parts)
	return b.String()
}

// deadcodeGroups returns the sets of files loaded together: each file with
// the files it sources, transitively.
func deadcodeGroups(files []*ProjectFile) [][]*ProjectFile {
	sourced := deadcodeSourced(files)
	var groups [][]*ProjectFile
	for _, f := range files {
		seen := map[*ProjectFile]bool{f: true}
		group := []*ProjectFile{f}
		for i := 0; i < len(group); i++ {
			for _, g := range sourced[group[i]] {
				if !seen[g] {
					seen[g] = true
					group = append(group, g)
				}
			}
		}
		groups = append(groups, group)
	}
	return groups
}

// deadcodeDuplicateFunction reports a function defined twice where both
// definitions are loaded together: twice at the top level of one file, or
// in two files of which one sources the other, or that a third one
// sources. The later definition, in the order bash loads them (a sourced
// file's where the source is), silently replaces the first. Two
// independent scripts that both define usage are not reported.
func deadcodeDuplicateFunction(p *workspace) {
	if !p.on("duplicate-function") {
		return
	}
	calls := deadcodeSourceCalls(p.Files)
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
				p.add(d.file, "duplicate-function", int(d.decl.Pos().Line()), int(d.decl.Pos().Col()), 1,
					fmt.Sprintf("%s is already defined at %s:%d: this definition replaces it", name, first.file.File.Path, first.decl.Pos().Line()))
			}
		}
	}
}

func init() {
	registerFileCheck(deadcodeEmptyFunction)
	registerFileCheck(deadcodeEmptyBlock)
	registerFileCheck(deadcodeRedundantJump)
	registerFileCheck(deadcodeElseAfterReturn)
	registerFileCheck(deadcodeLoopRunsOnce)
	registerFileCheck(deadcodeDeadStore)
}

// deadcodeStore is a plain assignment statement of one variable: x=v, or
// local x=v. It returns the name and the value.
func deadcodeStore(s *syntax.Stmt) (string, *syntax.Word, bool) {
	if s.Negated || s.Background || len(s.Redirs) > 0 {
		return "", nil, false
	}
	var a *syntax.Assign
	switch c := s.Cmd.(type) {
	case *syntax.CallExpr:
		if len(c.Args) != 0 || len(c.Assigns) != 1 {
			return "", nil, false
		}
		a = c.Assigns[0]
	case *syntax.DeclClause:
		// local x=v; not declare -n, -a, -i…: one plain assignment.
		if c.Variant.Value != "local" && c.Variant.Value != "declare" && c.Variant.Value != "typeset" {
			return "", nil, false
		}
		if len(c.Args) != 1 {
			return "", nil, false
		}
		a = c.Args[0]
		if a.Naked {
			return "", nil, false
		}
	default:
		return "", nil, false
	}
	if a.Name == nil || a.Append || a.Index != nil || a.Array != nil || deadcodeSpecialVars[a.Name.Value] {
		return "", nil, false
	}
	return a.Name.Value, a.Value, true
}

// deadcodeSpecialVars are variables whose assignment does something.
var deadcodeSpecialVars = map[string]bool{"RANDOM": true, "SRANDOM": true, "SECONDS": true, "OPTIND": true, "LINENO": true, "HISTCMD": true, "BASH_ARGV0": true}

// deadcodeOpaque reports whether a word may read name: it expands it, or
// runs code ($( … ), <( … )) that could, or uses indirection (${!x}).
func deadcodeOpaque(w *syntax.Word, name string) bool {
	if w == nil {
		return false
	}
	opaque := false
	syntax.Walk(w, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CmdSubst, *syntax.ProcSubst:
			opaque = true
		case *syntax.ParamExp:
			if c.Excl || (c.Param != nil && c.Param.Value == name) {
				opaque = true
			}
		case *syntax.Word:
			// x in $(( x + 1 )) is a word, not a ParamExp.
			if c.Lit() == name && c != w {
				opaque = true
			}
		}
		return !opaque
	})
	return opaque
}

// deadcodeDeadStore reports a value assigned, then assigned again before
// anything can read it. Bash variables are dynamic: any command between
// the two could read the first value (a function, an exported variable in
// a child process), so the second assignment must follow the first, with
// only assignments of other variables in between; and neither those values
// nor the new one may expand the variable or run code ($( … )).
func deadcodeDeadStore(in *inspector) {
	if !in.on("dead-store") {
		return
	}
	check := func(stmts []*syntax.Stmt) {
		for i, s := range stmts {
			name, _, ok := deadcodeStore(s)
			if !ok {
				continue
			}
			for _, next := range stmts[i+1:] {
				other, value, ok := deadcodeStore(next)
				if !ok || deadcodeOpaque(value, name) {
					break
				}
				if other == name {
					in.add("dead-store", s.Pos(), 1, fmt.Sprintf("the value of %s is overwritten before it is read: remove this assignment", name))
					break
				}
			}
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.File:
			check(c.Stmts)
		case *syntax.Block:
			check(c.Stmts)
		case *syntax.Subshell:
			check(c.Stmts)
		case *syntax.IfClause:
			check(c.Then)
		case *syntax.WhileClause:
			check(c.Do)
		case *syntax.ForClause:
			check(c.Do)
		case *syntax.CaseItem:
			check(c.Stmts)
		case *syntax.CmdSubst:
			check(c.Stmts)
		}
		return true
	})
}

// deadcodeLoopRunsOnce reports a loop whose body ends with break, return or
// exit: it never gets to a second iteration. A continue anywhere in the
// body can skip that end (the first file that matches: [[ -f $f ]] ||
// continue; …; break), so such a loop is not reported.
func deadcodeLoopRunsOnce(in *inspector) {
	if !in.on("loop-runs-once") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		var body []*syntax.Stmt
		var pos syntax.Pos
		switch c := n.(type) {
		case *syntax.WhileClause:
			body, pos = c.Do, c.WhilePos
		case *syntax.ForClause:
			body, pos = c.Do, c.ForPos
		default:
			return true
		}
		if len(body) == 0 {
			return true
		}
		switch name, _ := deadcodeCall(body[len(body)-1]); name {
		case "break", "return", "exit":
		default:
			return true
		}
		for _, s := range body {
			if deadcodeHasContinue(s) {
				return true
			}
		}
		in.add("loop-runs-once", pos, 1, "loop always stops in its first iteration: remove the loop, or the "+deadcodeLastName(body)+" at its end")
		return true
	})
}

func deadcodeLastName(body []*syntax.Stmt) string {
	name, _ := deadcodeCall(body[len(body)-1])
	return name
}

// deadcodeHasContinue reports whether a statement holds a continue, outside
// the functions it declares.
func deadcodeHasContinue(s *syntax.Stmt) bool {
	found := false
	syntax.Walk(s, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				if name, _ := static(c.Args[0]); name == "continue" {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// deadcodeJumps reports whether a block ends with return, exit, break or
// continue, also inside a { … } group.
func deadcodeJumps(stmts []*syntax.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	last := stmts[len(stmts)-1]
	if b, ok := last.Cmd.(*syntax.Block); ok && !last.Negated && !last.Background {
		return deadcodeJumps(b.Stmts)
	}
	switch name, _ := deadcodeCall(last); name {
	case "return", "exit", "break", "continue":
		return true
	}
	return false
}

// deadcodeElseAfterReturn reports an else after branches that all leave:
// its body can follow the if, one level less indented.
func deadcodeElseAfterReturn(in *inspector) {
	if !in.on("else-after-return") {
		return
	}
	elifs := map[*syntax.IfClause]bool{}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.IfClause)
		if !ok || elifs[c] || !c.ThenPos.IsValid() {
			return true
		}
		all := true
		e := c
		for ; e != nil && e.ThenPos.IsValid(); e = e.Else {
			if e != c {
				elifs[e] = true
			}
			if !deadcodeJumps(e.Then) {
				all = false
			}
		}
		if all && e != nil {
			in.add("else-after-return", e.Position, 1, "else after a branch that leaves: move its body after the fi")
		}
		return true
	})
}

// deadcodeCall returns the name and the arguments of a plain call
// statement, or "".
func deadcodeCall(s *syntax.Stmt) (string, []*syntax.Word) {
	if s == nil || s.Negated || s.Background || len(s.Redirs) > 0 {
		return "", nil
	}
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Assigns) > 0 || len(c.Args) == 0 {
		return "", nil
	}
	name, _ := static(c.Args[0])
	return name, c.Args[1:]
}

// deadcodeRedundantJump reports a return with no status as the last command
// of a function, and a continue as the last command of a loop body: both
// do what the end of the body does anyway. Not in a function that a trap
// runs: there, a return with no status returns the status from before the
// trap, not the status of the last command.
func deadcodeRedundantJump(in *inspector) {
	if !in.on("redundant-jump") {
		return
	}
	handlers := deadcodeTrapHandlers(in.tree)
	for _, fn := range funcDecls(in.tree) {
		body := deadcodeBody(fn)
		if len(body) == 0 || (fn.Name != nil && handlers[fn.Name.Value]) {
			continue
		}
		last := body[len(body)-1]
		if name, args := deadcodeCall(last); name == "return" && len(args) == 0 && len(body) > 1 {
			in.add("redundant-jump", last.Pos(), 1, "return at the end of a function changes nothing: remove it")
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		var body []*syntax.Stmt
		switch c := n.(type) {
		case *syntax.WhileClause:
			body = c.Do
		case *syntax.ForClause:
			body = c.Do
		default:
			return true
		}
		if len(body) < 2 {
			return true
		}
		last := body[len(body)-1]
		if name, args := deadcodeCall(last); name == "continue" {
			if v, _ := deadcodeLit(args); len(args) == 0 || v == "1" {
				in.add("redundant-jump", last.Pos(), 1, "continue at the end of a loop changes nothing: remove it")
			}
		}
		return true
	})
}

// deadcodeTrapHandlers returns the functions that a trap of the file runs,
// and the functions they call, transitively.
func deadcodeTrapHandlers(tree *syntax.File) map[string]bool {
	decls := map[string][]*syntax.FuncDecl{}
	for _, fn := range funcDecls(tree) {
		if fn.Name != nil {
			decls[fn.Name.Value] = append(decls[fn.Name.Value], fn)
		}
	}
	out := map[string]bool{}
	var queue []string
	for name := range exitStatusLostTraps(tree) {
		if decls[name] != nil {
			out[name] = true
			queue = append(queue, name)
		}
	}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		for _, fn := range decls[name] {
			syntax.Walk(fn.Body, func(n syntax.Node) bool {
				if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
					if callee, _ := static(c.Args[0]); decls[callee] != nil && !out[callee] {
						out[callee] = true
						queue = append(queue, callee)
					}
				}
				return true
			})
		}
	}
	return out
}

// deadcodeLit returns the static value of the first word, if any.
func deadcodeLit(words []*syntax.Word) (string, bool) {
	if len(words) == 0 {
		return "", false
	}
	return static(words[0])
}

// deadcodeEmpty reports whether a block does nothing: only `:` or `true`,
// and no comment (a comment says the emptiness is deliberate).
func deadcodeEmpty(stmts []*syntax.Stmt, last []syntax.Comment) bool {
	if len(last) > 0 {
		return false
	}
	for _, s := range stmts {
		if !deadcodeNoop(s) || len(s.Comments) > 0 {
			return false
		}
	}
	return true
}

// deadcodeEmptyBlock reports the then, elif, else, loop bodies and last
// case branches that do nothing.
func deadcodeEmptyBlock(in *inspector) {
	if !in.on("empty-block") {
		return
	}
	report := func(pos syntax.Pos, what string) {
		fix := "remove it"
		switch what {
		case "then":
			fix = "remove it, or invert the condition"
		case "loop body":
			fix = "remove the loop, or say in a comment that it waits on its condition"
		}
		in.add("empty-block", pos, 1, what+" does nothing: "+fix)
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			if c.ThenPos.IsValid() && deadcodeEmpty(c.Then, c.ThenLast) {
				report(c.ThenPos, "then")
			}
			if e := c.Else; e != nil && !e.ThenPos.IsValid() && deadcodeEmpty(e.Then, e.ThenLast) {
				report(e.Position, "else")
			}
		case *syntax.WhileClause:
			if deadcodeEmpty(c.Do, c.DoLast) {
				report(c.WhilePos, "loop body")
			}
		case *syntax.ForClause:
			if deadcodeEmpty(c.Do, c.DoLast) {
				report(c.ForPos, "loop body")
			}
		case *syntax.CaseClause:
			// An empty branch keeps its values out of the branches after
			// it; only the last one has nothing to keep them from.
			if n := len(c.Items); n > 0 {
				item := c.Items[n-1]
				if len(item.Comments) == 0 && deadcodeEmpty(item.Stmts, item.Last) {
					report(item.Pos(), "case branch")
				}
			}
		}
		return true
	})
}

// deadcodeBody returns the statements of a function body: { … } or ( … ).
func deadcodeBody(fn *syntax.FuncDecl) []*syntax.Stmt {
	switch c := fn.Body.Cmd.(type) {
	case *syntax.Block:
		return c.Stmts
	case *syntax.Subshell:
		return c.Stmts
	}
	return []*syntax.Stmt{fn.Body}
}

// deadcodeBodyComment reports whether the body of a function holds a
// comment.
func deadcodeBodyComment(fn *syntax.FuncDecl) bool {
	switch c := fn.Body.Cmd.(type) {
	case *syntax.Block:
		if len(c.Last) > 0 {
			return true
		}
	case *syntax.Subshell:
		if len(c.Last) > 0 {
			return true
		}
	}
	for _, s := range deadcodeBody(fn) {
		if len(s.Comments) > 0 {
			return true
		}
	}
	return false
}

// deadcodeNoop reports whether a statement does nothing: `:` or `true`,
// with no argument, redirection or assignment.
func deadcodeNoop(s *syntax.Stmt) bool {
	if s.Negated || s.Background || len(s.Redirs) > 0 {
		return false
	}
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Assigns) > 0 || len(c.Args) != 1 {
		return false
	}
	name, _ := static(c.Args[0])
	return name == ":" || name == "true"
}

// deadcodeReturnsZero reports whether a statement is `return` or `return 0`.
func deadcodeReturnsZero(s *syntax.Stmt) bool {
	if s.Negated || s.Background || len(s.Redirs) > 0 {
		return false
	}
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Assigns) > 0 || len(c.Args) == 0 || len(c.Args) > 2 {
		return false
	}
	if name, _ := static(c.Args[0]); name != "return" {
		return false
	}
	if len(c.Args) == 2 {
		v, _ := static(c.Args[1])
		return v == "0"
	}
	return true
}

// deadcodeEmptyFunction reports the functions that do nothing. A comment
// in the body says why (a hook that callers override), as the message
// asks: the function is not reported.
func deadcodeEmptyFunction(in *inspector) {
	if !in.on("empty-function") {
		return
	}
	for _, fn := range funcDecls(in.tree) {
		if fn.Name == nil || deadcodeBodyComment(fn) {
			continue
		}
		empty := true
		for _, s := range deadcodeBody(fn) {
			if !deadcodeNoop(s) && !deadcodeReturnsZero(s) {
				empty = false
			}
		}
		if empty {
			in.add("empty-function", fn.Pos(), 1, fn.Name.Value+" does nothing: remove it, or say why in a comment")
		}
	}
}
