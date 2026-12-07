package check

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/metrics"
)

func init() {
	registerFileCheck(conventionsVariableNaming)
	registerFileCheck(conventionsConstantNaming)
	registerFileCheck(conventionsMissingReadonly)
	registerFileCheck(conventionsMainFunction)
	registerFileCheck(conventionsFunctionsFirst)
	registerProjectCheck(conventionsFunctionKeyword)
	registerFileCheck(conventionsFileComment)
	registerFileCheck(conventionsFunctionCommentSections)
	registerFileCheck(conventionsTodoFormat)
	registerFileCheck(conventionsAliasInScript)
	registerFileCheck(conventionsStringAsArray)
	registerFileCheck(conventionsDuplicatedString)
	registerFileCheck(conventionsMagicNumber)
	registerFileCheck(conventionsFileExtension)
	registerFileCheck(conventionsSetuid)
	registerProjectCheck(conventionsShebangStyle)
}

// conventionsShebang returns the shell a shebang runs and the way it finds
// it, without options: "bash", "/usr/bin/env bash"; "" when the file has
// no shebang.
func conventionsShebang(firstLine string) (shell, style string) {
	if !strings.HasPrefix(firstLine, "#!") {
		return "", ""
	}
	fields := strings.Fields(strings.TrimPrefix(firstLine, "#!"))
	if len(fields) == 0 {
		return "", ""
	}
	interpreter := fields[0]
	if filepath.Base(interpreter) != "env" {
		return filepath.Base(interpreter), interpreter
	}
	for _, f := range fields[1:] {
		if strings.HasPrefix(f, "-") || strings.Contains(f, "=") {
			continue // env -S, env VAR=x
		}
		return filepath.Base(f), interpreter + " " + f
	}
	return "", ""
}

// conventionsShebangStyle reports the scripts that invoke their shell
// differently from most scripts of the project running the same shell:
// #!/bin/bash among #!/usr/bin/env bash. Options (#!/bin/bash -e) do not
// count, and sh and bash are different shells, compared apart. On a tie,
// the style of the first script, in path order, wins.
func conventionsShebangStyle(p *workspace) {
	if !p.on("shebang-style") {
		return
	}
	type script struct {
		file         *ProjectFile
		shell, style string
	}
	var scripts []script
	count := map[string]map[string]int{}
	first := map[string]string{}
	for _, f := range p.Files {
		firstLine, _, _ := strings.Cut(string(f.Src), "\n")
		shell, style := conventionsShebang(strings.TrimSuffix(firstLine, "\r"))
		if shell == "" {
			continue
		}
		scripts = append(scripts, script{f, shell, style})
		if count[shell] == nil {
			count[shell] = map[string]int{}
			first[shell] = style
		}
		count[shell][style]++
	}
	majority := map[string]string{}
	total := map[string]int{}
	for shell, styles := range count {
		names := make([]string, 0, len(styles))
		for style, n := range styles {
			names = append(names, style)
			total[shell] += n
		}
		sort.Strings(names)
		best := first[shell]
		for _, style := range names {
			if styles[style] > styles[best] {
				best = style
			}
		}
		majority[shell] = best
	}
	for _, s := range scripts {
		want := majority[s.shell]
		if s.style == want {
			continue
		}
		p.found = append(p.found, Finding{
			Rule: "shebang-style", Location: Location{Path: s.file.File.Path, Line: 1}, Value: 1,
			Message: fmt.Sprintf("#!%s runs %s, the other %s scripts use #!%s (%d of %d): use one", s.style, s.shell, s.shell, want, count[s.shell][want], total[s.shell]),
		})
	}
}

// conventionsSetuid reports a script with the setuid or setgid bit. The
// kernel ignores the bit on scripts on most systems (Linux among them), and
// where it does not, the interpreter can be tricked into running other code
// with the owner's rights (Google's shell style guide forbids it).
func conventionsSetuid(in *inspector) {
	if !in.on("setuid") {
		return
	}
	info, err := os.Stat(in.file.Path)
	if err != nil {
		return
	}
	var bits []string
	if info.Mode()&os.ModeSetuid != 0 {
		bits = append(bits, "setuid")
	}
	if info.Mode()&os.ModeSetgid != 0 {
		bits = append(bits, "setgid")
	}
	if len(bits) == 0 {
		return
	}
	bit, it := "bit", "it"
	if len(bits) > 1 {
		bit, it = "bits", "them"
	}
	in.addFile("setuid", 1, fmt.Sprintf("script has the %s %s: most kernels ignore %s on scripts, and where honoured a script cannot use %s safely; use sudo with a rule for this command", strings.Join(bits, " and "), bit, it, it))
}

// conventionsFileExtension reports an executable script whose name ends in
// .sh or .bash. Google's shell style guide: executables have no extension
// (the language is a detail of the command, and may change), libraries end
// in .sh and are not executable. Only the file mode tells an executable,
// so a file that cannot be read with os.Stat is skipped.
func conventionsFileExtension(in *inspector) {
	if !in.on("file-extension") {
		return
	}
	info, err := os.Stat(in.file.Path)
	if err != nil || info.Mode()&0o111 == 0 {
		return
	}
	base := filepath.Base(in.file.Path)
	ext := filepath.Ext(base)
	if ext != ".sh" && ext != ".bash" {
		return
	}
	in.addFile("file-extension", 1, fmt.Sprintf("%s is an executable with an extension: name it %s, and keep %s for libraries", base, strings.TrimSuffix(base, ext), ext))
}

// conventionsCountOrStatus reports whether a word is $# or $?, quoted or
// not: the count of arguments and the status of a command, which are
// compared with plain numbers ($? -ge 128).
func conventionsCountOrStatus(w *syntax.Word) bool {
	if w == nil || len(w.Parts) != 1 {
		return false
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok && len(dq.Parts) == 1 {
		part = dq.Parts[0]
	}
	p, ok := part.(*syntax.ParamExp)
	return ok && p.Param != nil && (p.Param.Value == "#" || p.Param.Value == "?")
}

// conventionsMagicNumber reports the numbers of a computation or a
// comparison that have no name: (( tries > 5 )), [[ $n -ge 30 ]]. 0, 1 and
// 2 (and -1) are not magic, nor is a number assigned to a variable, which
// names it ((( max = 5 ))), nor one compared with $# or $?, the count of
// arguments and a status. Indexes, exit statuses and the arguments of
// commands (sleep 5) are not computations and are not read. A quoted
// expression of let (let 'n = x * 8') is read too, its findings on the word.
func conventionsMagicNumber(in *inspector) {
	if !in.on("magic-number") {
		return
	}
	var at syntax.Pos // set while reading a quoted let expression: where it is
	report := func(w *syntax.Word) {
		v, ok := static(w)
		if !ok {
			return
		}
		n, err := strconv.Atoi(v)
		if err != nil || (n >= -1 && n <= 2) {
			return
		}
		pos := w.Pos()
		if at.IsValid() {
			pos = at
		}
		in.add("magic-number", pos, 1, fmt.Sprintf("%s is a magic number: name it with a readonly constant", v))
	}
	var arithm func(x syntax.ArithmExpr)
	arithm = func(x syntax.ArithmExpr) {
		switch a := x.(type) {
		case *syntax.Word:
			report(a)
		case *syntax.BinaryArithm:
			if _, literal := a.Y.(*syntax.Word); literal && a.Op == syntax.Assgn {
				arithm(a.X)
				return // max = 5 names the number
			}
			x, _ := a.X.(*syntax.Word)
			y, _ := a.Y.(*syntax.Word)
			if conventionsCountOrStatus(x) || conventionsCountOrStatus(y) {
				return // $# == 3, $? == 5
			}
			arithm(a.X)
			arithm(a.Y)
		case *syntax.UnaryArithm:
			arithm(a.X)
		case *syntax.ParenArithm:
			arithm(a.X)
		}
	}
	compare := func(x, y *syntax.Word) {
		if conventionsCountOrStatus(x) || conventionsCountOrStatus(y) {
			return
		}
		report(x)
		report(y)
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ArithmCmd:
			arithm(c.X)
		case *syntax.ArithmExp:
			arithm(c.X)
		case *syntax.LetClause:
			for _, x := range c.Exprs {
				if q := conventionsQuotedArithm(x); q != nil {
					at = x.Pos()
					arithm(q)
					at = syntax.Pos{}
					continue
				}
				arithm(x)
			}
		case *syntax.CStyleLoop:
			for _, x := range []syntax.ArithmExpr{c.Init, c.Cond, c.Post} {
				if x != nil {
					arithm(x)
				}
			}
		case *syntax.BinaryTest:
			switch c.Op {
			case syntax.TsEql, syntax.TsNeq, syntax.TsLss, syntax.TsLeq, syntax.TsGtr, syntax.TsGeq:
				x, okX := c.X.(*syntax.Word)
				y, okY := c.Y.(*syntax.Word)
				if okX && okY {
					compare(x, y)
				}
			}
		case *syntax.CallExpr:
			if name, _ := static(conventionsFirstWord(c)); name == "[" || name == "test" {
				for i := 2; i+1 < len(c.Args); i++ {
					switch op, _ := static(c.Args[i]); op {
					case "-eq", "-ne", "-lt", "-le", "-gt", "-ge":
						compare(c.Args[i-1], c.Args[i+1])
					}
				}
			}
		}
		return true
	})
}

// conventionsQuotedArithm parses an argument of let that is quoted, as in
// let 'n = x * 8', which bash reads as an expression: nil for anything else.
func conventionsQuotedArithm(x syntax.ArithmExpr) syntax.ArithmExpr {
	w, ok := x.(*syntax.Word)
	if !ok || len(w.Parts) == 0 {
		return nil
	}
	if _, lit := w.Parts[0].(*syntax.Lit); lit && len(w.Parts) == 1 {
		return nil
	}
	v, ok := static(w)
	if !ok {
		return nil
	}
	q, err := syntax.NewParser().Arithmetic(strings.NewReader(v))
	if err != nil {
		return nil
	}
	return q
}

// conventionsMinString is the shortest string duplicated-string counts:
// short words (a flag, a branch name) are repeated for good.
const conventionsMinString = 10

// conventionsDuplicatedString reports a string written again and again in
// a file: a path, a host, a message. Each occurrence is a candidate whose
// value is its rank, so that Findings keeps those after the max: the third
// one by default. Only static words of at least 10 characters count, as
// arguments or assigned values; options (--no-pager), URLs (hardcoded-uri)
// and heredoc bodies do not.
func conventionsDuplicatedString(in *inspector) {
	if !in.on("duplicated-string") {
		return
	}
	first := map[string]int{}
	seen := map[string]int{}
	count := func(w *syntax.Word) {
		v, ok := static(w)
		if !ok || len(v) < conventionsMinString || strings.HasPrefix(v, "-") || strings.Contains(v, "://") {
			return
		}
		seen[v]++
		if seen[v] == 1 {
			first[v] = int(w.Pos().Line())
			return
		}
		in.add("duplicated-string", w.Pos(), seen[v], fmt.Sprintf("%q is written %d times (first on line %d): make it a constant", v, seen[v], first[v]))
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			count(c.Word)
			return false // not the heredoc body
		case *syntax.CallExpr:
			for i, w := range c.Args {
				if i > 0 { // the command is a name, not a string
					count(w)
				}
			}
			for _, a := range c.Assigns {
				count(a.Value)
			}
		case *syntax.DeclClause:
			for _, a := range c.Args {
				if a.Name != nil {
					count(a.Value)
				}
			}
		}
		return true
	})
}

// conventionsStringAsArray reports a list of options kept in a string
// (opts="-a -v") and split by an unquoted expansion ($opts) as arguments of
// a command. The split also globs, and an option that holds a space or a
// quote cannot be written: an array keeps each word whole.
func conventionsStringAsArray(in *inspector) {
	if !in.on("string-as-array") {
		return
	}
	lists := map[string]bool{}
	assign := func(a *syntax.Assign) {
		if a.Name == nil || a.Array != nil || a.Index != nil {
			return
		}
		v, ok := static(a.Value)
		if ok && conventionsOptionList(v) {
			lists[a.Name.Value] = true
		}
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			for _, a := range c.Args {
				assign(a)
			}
		case *syntax.CallExpr:
			for _, a := range c.Assigns {
				assign(a)
			}
		}
		return true
	})
	if len(lists) == 0 {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		for i, w := range c.Args {
			if len(w.Parts) != 1 {
				continue
			}
			p, ok := w.Parts[0].(*syntax.ParamExp)
			if !ok || p.Param == nil || p.Index != nil || p.Length || p.Excl || p.Exp != nil || p.Repl != nil || p.Slice != nil {
				continue
			}
			if !lists[p.Param.Value] {
				continue
			}
			name := p.Param.Value
			msg := fmt.Sprintf("$%s splits a string of options into words: make it an array, %s=(…), and pass \"${%s[@]}\"", name, name, name)
			if i == 0 {
				msg = fmt.Sprintf("$%s splits a string into a command and its options: make it an array, %s=(…), and run \"${%s[@]}\"", name, name, name)
			}
			in.add("string-as-array", w.Pos(), 1, msg)
		}
		return true
	})
}

// conventionsOptionList reports whether a string is a list of words with
// an option among them: "-a -v", "ls -l".
func conventionsOptionList(v string) bool {
	words := strings.Fields(v)
	if len(words) < 2 {
		return false
	}
	for _, w := range words {
		if len(w) > 1 && w[0] == '-' {
			return true
		}
	}
	return false
}

// conventionsAliasInScript reports alias definitions: aliases are not
// expanded in a non-interactive script unless expand_aliases is set, take
// no arguments, and are read before the line runs. A function does the job.
func conventionsAliasInScript(in *inspector) {
	if !in.on("alias-in-script") {
		return
	}
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 2 {
			return true
		}
		if name, _ := static(c.Args[0]); name != "alias" {
			return true
		}
		for _, w := range c.Args[1:] {
			if v, _ := static(w); strings.Contains(v, "=") {
				in.add("alias-in-script", c.Pos(), 1, fmt.Sprintf("alias %s: a script does not expand aliases by default; define a function", strings.SplitN(v, "=", 2)[0]))
				break
			}
		}
		return true
	})
}

// conventionsTodoFormat reports the TODO, FIXME, XXX and HACK markers that
// do not follow the pattern, by default with an owner: TODO(alice): ….
func conventionsTodoFormat(in *inspector) {
	if !in.on("todo-format") {
		return
	}
	re := conventionsPattern(in.s, "todo-format")
	for _, c := range allComments(in.tree) {
		for _, loc := range todo.FindAllStringIndex(c.Text, -1) {
			if !re.MatchString(c.Text[loc[0]:]) {
				in.add("todo-format", c.Hash, 1, fmt.Sprintf("%s comment does not match %s (say who owns it, TODO(name): …)", c.Text[loc[0]:loc[1]], re))
				break
			}
		}
	}
}

// conventionsArgumentWords are what a comment says of the arguments of a
// function: an Arguments section (Google's template), a $1, or a <name>
// placeholder.
var conventionsArgumentWords = regexp.MustCompile(`(?i)\b(arguments?|args?|params?|parameters?|usage)\b|\$\{?[1-9@*#]|<[\w.-]+>`)

// conventionsFunctionCommentSections reports the functions that have a
// header comment and take arguments, but whose comment does not describe
// them.
func conventionsFunctionCommentSections(in *inspector) {
	if !in.on("function-comment-sections") {
		return
	}
	for _, fn := range funcDecls(in.tree) {
		comment := conventionsHeader(in.lines, int(fn.Pos().Line()))
		if comment == "" || !conventionsTakesArguments(fn) || conventionsArgumentWords.MatchString(comment) {
			continue
		}
		f := in.file.Function(fn.Name.Value)
		if f == nil {
			continue
		}
		in.addFunc("function-comment-sections", f, 1, fmt.Sprintf("the comment of %s does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>)", fn.Name.Value))
	}
}

// conventionsHeader returns the text of the comment lines right above line,
// directives excepted, or "".
func conventionsHeader(lines []string, line int) string {
	var parts []string
	for l := line - 1; l > 0 && l <= len(lines); l-- {
		t := strings.TrimSpace(lines[l-1])
		if !strings.HasPrefix(t, "#") || strings.HasPrefix(t, "#!") {
			break
		}
		if text := strings.TrimPrefix(t, "#"); !directive(text) {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n")
}

// conventionsTakesArguments reports whether a function reads its
// arguments: $1…, $@, $*, $#, or shift.
func conventionsTakesArguments(fn *syntax.FuncDecl) bool {
	takes := false
	walkBody(fn, false, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ParamExp:
			if c.Param != nil {
				switch v := c.Param.Value; {
				case v == "@" || v == "*" || v == "#":
					takes = true
				case len(v) > 0 && v[0] >= '1' && v[0] <= '9':
					takes = true
				}
			}
		case *syntax.CallExpr:
			if name, _ := static(conventionsFirstWord(c)); name == "shift" {
				takes = true
			}
		}
		return !takes
	})
	return takes
}

// conventionsFirstWord returns the first word of a call, or nil.
func conventionsFirstWord(c *syntax.CallExpr) *syntax.Word {
	if len(c.Args) == 0 {
		return nil
	}
	return c.Args[0]
}

// conventionsFileComment reports a file that does not start with a comment
// saying what it is: after the shebang, blank lines and directives
// (# shellcheck …, # vim: …), the first line must be a comment.
func conventionsFileComment(in *inspector) {
	if !in.on("file-comment") {
		return
	}
	for i, line := range in.lines {
		t := strings.TrimSpace(line)
		switch {
		case i == 0 && strings.HasPrefix(t, "#!"), t == "":
			continue
		case strings.HasPrefix(t, "#") && directive(strings.TrimPrefix(t, "#")):
			continue
		case strings.HasPrefix(t, "#"):
			return
		}
		break
	}
	in.addFile("file-comment", 1, "file does not start with a comment: say what it does, and how to use it")
}

// conventionsFuncStyles are the ways to declare a function, the preferred
// one first (Google's shell style guide: parentheses required).
var conventionsFuncStyles = []string{"f()", "function f()", "function f"}

func conventionsFuncStyle(fn *syntax.FuncDecl) string {
	switch {
	case !fn.RsrvWord:
		return "f()"
	case fn.Parens:
		return "function f()"
	}
	return "function f"
}

// conventionsFunctionKeyword reports the function declarations whose style
// (f(), function f, function f()) is not the most common one in the
// project: bash accepts the three, a project should pick one.
func conventionsFunctionKeyword(p *workspace) {
	if !p.on("function-keyword") {
		return
	}
	type decl struct {
		file *ProjectFile
		fn   *syntax.FuncDecl
	}
	var decls []decl
	count := map[string]int{}
	for _, f := range p.Files {
		for _, fn := range funcDecls(f.Tree) {
			decls = append(decls, decl{f, fn})
			count[conventionsFuncStyle(fn)]++
		}
	}
	majority := conventionsFuncStyles[0]
	for _, style := range conventionsFuncStyles {
		if count[style] > count[majority] {
			majority = style
		}
	}
	for _, d := range decls {
		if style := conventionsFuncStyle(d.fn); style != majority {
			p.add(d.file, "function-keyword", int(d.fn.Pos().Line()), int(d.fn.Pos().Col()), 1,
				fmt.Sprintf("%s is declared as %s, the project declares functions as %s (%d of %d): use one style", d.fn.Name.Value, style, majority, count[majority], len(decls)))
		}
	}
}

// conventionsFunctionsFirst reports the functions defined, at the top level,
// after code that does work: a reader has to find the definitions between
// the steps, and a step that runs before a definition cannot call it.
func conventionsFunctionsFirst(in *inspector) {
	if !in.on("functions-first") {
		return
	}
	var first *syntax.Stmt
	for _, s := range in.tree.Stmts {
		fn, isFunc := s.Cmd.(*syntax.FuncDecl)
		switch {
		case isFunc && first != nil:
			in.found = append(in.found, Finding{
				Rule: "functions-first", Location: Location{Path: in.file.Path, Line: int(fn.Pos().Line()), EndLine: int(fn.End().Line())},
				Function: fn.Name.Value, Value: 1,
				Message: fmt.Sprintf("%s is defined after code that runs (line %d): define the functions first, after the constants", fn.Name.Value, first.Pos().Line()),
			})
		case first == nil && conventionsRuns(s):
			first = s
		}
	}
}

// conventionsSetup are the top-level commands that set a script up rather
// than do its work.
var conventionsSetup = map[string]bool{"set": true, "shopt": true, "trap": true, "source": true, ".": true, "umask": true, "readonly": true, "export": true, "declare": true, "typeset": true, ":": true}

// conventionsRuns reports whether a top-level statement does work: anything
// but a function definition, an assignment or a setup command.
func conventionsRuns(s *syntax.Stmt) bool {
	switch c := s.Cmd.(type) {
	case *syntax.FuncDecl, *syntax.DeclClause:
		return false
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return false // an assignment
		}
		name, _ := static(c.Args[0])
		return !conventionsSetup[name]
	}
	return true
}

// conventionsCallsDefined reports whether a statement calls a function of
// the file: main "$@", or [[ ${BASH_SOURCE[0]} == "$0" ]] && main "$@".
func conventionsCallsDefined(s *syntax.Stmt, defined map[string]bool) bool {
	found := false
	syntax.Walk(s, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			if name, _ := static(c.Args[0]); defined[name] {
				found = true
			}
		}
		return !found
	})
	return found
}

// conventionsMainFunction reports a long script that does its work at the
// top level instead of in a main function called on its last line. The
// value is the length of the file: a short script is fine as it is.
func conventionsMainFunction(in *inspector) {
	if !in.on("main-function") || !strings.HasPrefix(in.lines[0], "#!") {
		return
	}
	defined := map[string]bool{}
	for _, fn := range in.file.Functions {
		defined[fn.Name] = true
	}
	stmts := in.tree.Stmts
	if n := len(stmts); n > 0 && conventionsCallsDefined(stmts[n-1], defined) {
		stmts = stmts[:n-1]
	}
	for _, s := range stmts {
		if conventionsRuns(s) {
			in.addFile("main-function", in.file.Lines, fmt.Sprintf("script is %d lines long and runs its code at the top level: move it into a main function, called last with main \"$@\"", in.file.Lines))
			return
		}
	}
}

// conventionsMissingReadonly reports the globals of a script assigned once,
// at the top level, to a value with no expansion, and never changed
// anywhere else in the file: constants that do not say so.
func conventionsMissingReadonly(in *inspector) {
	if !in.on("missing-readonly") || !strings.HasPrefix(in.lines[0], "#!") {
		return
	}
	changes := conventionsAssignments(in.tree)
	for _, s := range in.tree.Stmts {
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Args) > 0 || len(s.Redirs) > 0 {
			continue
		}
		for _, a := range c.Assigns {
			if a.Append || a.Index != nil || a.Array != nil || changes[a.Name.Value] != 1 {
				continue
			}
			if _, ok := static(a.Value); !ok && a.Value != nil {
				continue
			}
			in.add("missing-readonly", a.Pos(), 1, fmt.Sprintf("%s is assigned once and never changed: declare it readonly", a.Name.Value))
		}
	}
}

// conventionsAssignments counts, per name, the places a file assigns,
// declares, exports or unsets a variable, functions included: any way its
// value or attributes can change.
func conventionsAssignments(tree *syntax.File) map[string]int {
	count := map[string]int{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			for _, a := range c.Args {
				if a.Name != nil {
					count[a.Name.Value]++
				}
			}
		case *syntax.CallExpr:
			for _, a := range c.Assigns {
				count[a.Name.Value]++
			}
			if len(c.Args) == 0 {
				return true
			}
			name, _ := static(c.Args[0])
			if name == "unset" {
				for _, w := range c.Args[1:] {
					v, _ := static(w)
					count[v]++
				}
			}
			for _, w := range assignedBy(name, c.Args[1:]) {
				v, _ := static(w)
				count[v]++
			}
		case *syntax.ForClause:
			if iter, ok := c.Loop.(*syntax.WordIter); ok {
				count[iter.Name.Value]++
			}
		case *syntax.ParamExp:
			// ${X:=default} and ${X=default} assign X.
			if c.Param != nil && c.Exp != nil && (c.Exp.Op == syntax.AssignUnsetOrNull || c.Exp.Op == syntax.AssignUnset) {
				count[c.Param.Value]++
			}
		case *syntax.BinaryArithm:
			if w, ok := c.X.(*syntax.Word); ok && isArithmAssign(c.Op) {
				count[w.Lit()]++
			}
		case *syntax.UnaryArithm:
			if w, ok := c.X.(*syntax.Word); ok && (c.Op == syntax.Inc || c.Op == syntax.Dec) {
				count[w.Lit()]++
			}
		}
		return true
	})
	return count
}

// conventionsConstantNaming reports the constants and environment
// variables whose name does not match the pattern: names declared with
// readonly or export, or with declare -r / -x outside functions (or with
// -g inside one). local -r is a local constant: variable-naming.
func conventionsConstantNaming(in *inspector) {
	if !in.on("constant-naming") {
		return
	}
	re := conventionsPattern(in.s, "constant-naming")
	syntax.Walk(in.tree, func(n syntax.Node) bool {
		d, ok := n.(*syntax.DeclClause)
		if !ok {
			return true
		}
		flags := conventionsDeclFlags(d)
		if strings.ContainsAny(flags, "fn") {
			return true // export -f, declare -n: functions and references
		}
		switch d.Variant.Value {
		case "readonly", "export":
		case "declare", "typeset":
			if !strings.ContainsAny(flags, "rx") {
				return true
			}
			inFunction := in.file.FunctionAt(int(d.Pos().Line())).Name != metrics.TopLevel
			if inFunction && !strings.ContainsRune(flags, 'g') {
				return true
			}
		default:
			return true
		}
		for _, a := range d.Args {
			if a.Name == nil || re.MatchString(a.Name.Value) {
				continue
			}
			in.add("constant-naming", a.Name.Pos(), 1, fmt.Sprintf("constant name %s does not match %s", a.Name.Value, re))
		}
		return true
	})
}

// conventionsPattern returns the pattern of a rule: the configuration's, or
// the default.
func conventionsPattern(s *Settings, rule string) *regexp.Regexp {
	if s != nil {
		if re := s.Pattern(rule); re != nil {
			return re
		}
	}
	r, _ := Lookup(rule)
	return regexp.MustCompile(r.DefaultPattern)
}

// conventionsVariableNaming reports the variables a function declares
// (local, declare, typeset) whose name does not match the pattern.
func conventionsVariableNaming(in *inspector) {
	if !in.on("variable-naming") {
		return
	}
	re := conventionsPattern(in.s, "variable-naming")
	for _, fn := range funcDecls(in.tree) {
		walkBody(fn, false, func(n syntax.Node) bool {
			d, ok := n.(*syntax.DeclClause)
			if !ok {
				return true
			}
			flags := conventionsDeclFlags(d)
			switch d.Variant.Value {
			case "local", "declare", "typeset":
				if strings.ContainsRune(flags, 'g') {
					return true // a global: constant-naming
				}
			default:
				return true // export, readonly, nameref
			}
			constant := conventionsPattern(in.s, "constant-naming")
			for _, a := range d.Args {
				if a.Name == nil || re.MatchString(a.Name.Value) || conventionsShellVariable(a.Name.Value) {
					continue
				}
				if strings.ContainsAny(flags, "rx") && constant.MatchString(a.Name.Value) {
					continue // local -r MAX=3, local -x NAME: a constant or an environment variable, named like one
				}
				in.add("variable-naming", a.Name.Pos(), 1, fmt.Sprintf("variable name %s does not match %s", a.Name.Value, re))
			}
			return true
		})
	}
}

// conventionsDeclFlags returns the option letters of a declaration:
// "ri" for declare -r -i.
func conventionsDeclFlags(d *syntax.DeclClause) string {
	var b strings.Builder
	for _, a := range d.Args {
		if a.Name != nil || !a.Naked {
			continue
		}
		if v, ok := static(a.Value); ok && strings.HasPrefix(v, "-") {
			b.WriteString(v[1:])
		}
	}
	return b.String()
}

// conventionsShellVariables are the variables of the shell and of the
// environment that a function makes local to change its behaviour for a
// while (local IFS=, LC_ALL=C): their names are not the script's to choose.
var conventionsShellVariables = map[string]bool{}

func init() {
	for _, name := range strings.Fields(`IFS PATH CDPATH HOME PWD OLDPWD SHELL SHELLOPTS BASHOPTS
		OPTIND OPTARG OPTERR REPLY TMOUT TMPDIR TZ LANG LANGUAGE UMASK PS1 PS2 PS3 PS4
		FUNCNAME LINENO SECONDS RANDOM GLOBIGNORE TIMEFORMAT HISTFILE HISTSIZE HISTCONTROL
		COLUMNS LINES TERM EDITOR VISUAL PAGER USER LOGNAME MAILPATH`) {
		conventionsShellVariables[name] = true
	}
}

// conventionsShellVariable reports whether a name belongs to the shell or
// the environment: one of conventionsShellVariables, or LC_*, BASH_*.
func conventionsShellVariable(name string) bool {
	return conventionsShellVariables[name] || strings.HasPrefix(name, "LC_") || strings.HasPrefix(name, "BASH_")
}
