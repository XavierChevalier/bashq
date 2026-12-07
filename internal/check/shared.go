package check

import (
	"bytes"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/metrics"
)

// ExitStatusLostTraps returns the words of the commands that traps run:
// trap cleanup EXIT, trap 'on_exit $?' EXIT INT. A function among them is
// a trap handler: in an EXIT trap, a bare exit keeps the status of the
// script; in any trap, a bare return keeps the status from before the
// trap.
func ExitStatusLostTraps(tree *syntax.File) map[string]bool {
	out := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok {
			return true
		}
		name, args := Command(c)
		if name != "trap" || len(args) == 0 {
			return true
		}
		if v, _ := Static(args[0]); v == "--" && len(args) > 1 {
			args = args[1:]
		}
		for _, text := range ExitStatusLostText(args[:1]) {
			for _, field := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(" \t\n;&|(){}'\"", r) }) {
				out[field] = true
			}
		}
		return true
	})
	return out
}

// ReadonlyInFunctionHooks are the hooks of a bashx test file: bashx runs
// before_each and after_each in the subshell of each case, and before_all
// once.
var ReadonlyInFunctionHooks = map[string]bool{"before_all": true, "before_each": true, "after_each": true}

// DeadcodeGroups returns the sets of files loaded together: each file with
// the files it sources, transitively.
func DeadcodeGroups(files []*ProjectFile) [][]*ProjectFile {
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

// LogicFileTests are the unary operators of [[ ]], [ and test that check
// a path.
var LogicFileTests = map[string]bool{
	"-e": true, "-f": true, "-d": true, "-r": true, "-w": true, "-x": true, "-s": true, "-L": true,
	"-h": true, "-a": true, "-b": true, "-c": true, "-p": true, "-S": true,
}

// ReliabilityStmtLists returns the lists of statements a node holds.
func ReliabilityStmtLists(n syntax.Node) [][]*syntax.Stmt {
	switch c := n.(type) {
	case *syntax.File:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.Block:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.Subshell:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.IfClause:
		return [][]*syntax.Stmt{c.Then}
	case *syntax.WhileClause:
		return [][]*syntax.Stmt{c.Do}
	case *syntax.ForClause:
		return [][]*syntax.Stmt{c.Do}
	case *syntax.CaseItem:
		return [][]*syntax.Stmt{c.Stmts}
	case *syntax.CmdSubst:
		return [][]*syntax.Stmt{c.Stmts}
	}
	return nil
}

// ReliabilityShellOptions returns the options a file turns on, in its
// shebang or with a set at its top level: errexit, nounset, pipefail….
func ReliabilityShellOptions(in *Inspector) map[string]bool {
	on := map[string]bool{}
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		SetOptions(strings.Fields(strings.TrimPrefix(in.Lines[0], "#!")), on)
	}
	for _, s := range in.Tree.Stmts {
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			continue
		}
		if name, _ := Static(c.Args[0]); name != "set" {
			continue
		}
		var args []string
		for _, w := range c.Args[1:] {
			v, _ := Static(w)
			args = append(args, v)
		}
		SetOptions(args, on)
	}
	return on
}

// ReliabilityErrexit reports whether a file turns errexit on, in its
// shebang or with a set at its top level.
func ReliabilityErrexit(in *Inspector) bool { return ReliabilityShellOptions(in)["errexit"] }

// ReliabilityLibrary reports whether a file is a library, which scripts
// source rather than run: no shebang, at least one function, and no read
// of the script's arguments outside functions. A file without a shebang
// that has no function, or that runs main "$@", is a script run with
// bash x.sh.
func ReliabilityLibrary(in *Inspector) bool {
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		return false
	}
	if len(in.File.Functions) == 0 {
		return false
	}
	args := false
	for _, s := range in.Tree.Stmts {
		syntax.Walk(s, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return false
			case *syntax.ParamExp:
				if c.Param != nil && (c.Param.Value == "@" || c.Param.Value == "*" || c.Param.Value == "#" || (c.Param.Value >= "1" && c.Param.Value <= "9")) {
					args = true
				}
			}
			return !args
		})
	}
	return !args
}

// ReliabilityExpand replaces the arguments that only expand a variable
// ("${opts[@]}", $opts) with the words the file assigns to it.
func ReliabilityExpand(args []*syntax.Word, values map[string][]*syntax.Word) []*syntax.Word {
	var out []*syntax.Word
	for _, w := range args {
		parts := w.Parts
		if len(parts) == 1 {
			if dq, ok := parts[0].(*syntax.DblQuoted); ok {
				parts = dq.Parts
			}
		}
		if len(parts) == 1 {
			if p, ok := parts[0].(*syntax.ParamExp); ok && p.Param != nil && values[p.Param.Value] != nil {
				out = append(out, values[p.Param.Value]...)
				continue
			}
		}
		out = append(out, w)
	}
	return out
}

// ReliabilityDeclFlags returns the option arguments of a declaration:
// declare -A, local -rn.
func ReliabilityDeclFlags(c *syntax.DeclClause) []string {
	var out []string
	for _, a := range c.Args {
		if a.Naked && a.Name == nil {
			if v, ok := Static(a.Value); ok && strings.HasPrefix(v, "-") {
				out = append(out, v)
			}
		}
	}
	return out
}

// ReliabilityOptionValues returns the static words assigned to each
// variable of a file: SSH_OPTS=(-o ConnectTimeout=10) gives SSH_OPTS its
// two words, CURL_OPTS='--max-time 5' its two fields. Options kept in a
// constant are as good as written on the command.
func ReliabilityOptionValues(tree *syntax.File) map[string][]*syntax.Word {
	values := map[string][]*syntax.Word{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		a, ok := n.(*syntax.Assign)
		if !ok || a.Name == nil {
			return true
		}
		if a.Array != nil {
			for _, e := range a.Array.Elems {
				if e.Value != nil {
					values[a.Name.Value] = append(values[a.Name.Value], e.Value)
				}
			}
			return true
		}
		if v, ok := Static(a.Value); ok {
			for _, f := range strings.Fields(v) {
				values[a.Name.Value] = append(values[a.Name.Value], &syntax.Word{Parts: []syntax.WordPart{&syntax.Lit{Value: f}}})
			}
		}
		return true
	})
	return values
}

// ReliabilityFirst returns the first word of a call, or nil.
func ReliabilityFirst(c *syntax.CallExpr) *syntax.Word {
	if len(c.Args) == 0 {
		return nil
	}
	return c.Args[0]
}

func SecurityhostSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.Fields(words) {
		set[w] = true
	}
	return set
}

// ConventionsShebang returns the shell a shebang runs and the way it finds
// it, without options: "bash", "/usr/bin/env bash"; "" when the file has
// no shebang.
func ConventionsShebang(firstLine string) (shell, style string) {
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

// deadcodeSourced returns, for every file, the files of the project it
// sources.
func deadcodeSourced(files []*ProjectFile) map[*ProjectFile][]*ProjectFile {
	out := map[*ProjectFile][]*ProjectFile{}
	for f, calls := range DeadcodeSourceCalls(files) {
		for _, c := range calls {
			out[f] = append(out[f], c.File)
		}
	}
	return out
}

// ExitStatusLostText returns the literal text of words, an expansion
// counting as a blank.
func ExitStatusLostText(words []*syntax.Word) []string {
	var out []string
	for _, w := range words {
		var b strings.Builder
		for _, part := range w.Parts {
			switch p := part.(type) {
			case *syntax.Lit:
				b.WriteString(p.Value)
			case *syntax.SglQuoted:
				b.WriteString(p.Value)
			case *syntax.DblQuoted:
				for _, inner := range p.Parts {
					if lit, ok := inner.(*syntax.Lit); ok {
						b.WriteString(lit.Value)
					} else {
						b.WriteString(" ")
					}
				}
			default:
				b.WriteString(" ")
			}
		}
		out = append(out, b.String())
	}
	return out
}

// LayoutIndentUnit parses the indent option: a number of spaces, or "tab"
// (also "0", as in shfmt -i 0) for tabs. ok is false for any other value.
func LayoutIndentUnit(value string) (spaces int, tabs, ok bool) {
	if value == "tab" || value == "0" {
		return 0, true, true
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > 16 {
		return 0, false, false
	}
	return n, false, true
}

// LayoutData tells, per line, whether its start or its end is inside data:
// a heredoc body, or a quoted string over several lines. The blanks there
// are part of the data, not layout.
type LayoutData struct {
	StartIn map[int]bool // the line starts inside data
	EndIn   map[int]bool // the line ends inside data
}

func LayoutDataLines(in *Inspector) LayoutData {
	d := LayoutData{StartIn: map[int]bool{}, EndIn: map[int]bool{}}
	span := func(from, to syntax.Pos, wholeFirst bool) {
		if !from.IsValid() || !to.IsValid() {
			return
		}
		first, last := int(from.Line()), int(to.Line())
		if wholeFirst {
			// A heredoc body: every line of it is data, start and end.
			if to.Col() == 1 {
				last--
			}
			for l := first; l <= last; l++ {
				d.StartIn[l], d.EndIn[l] = true, true
			}
			return
		}
		// A string from the middle of first to the middle of last.
		for l := first; l < last; l++ {
			d.EndIn[l] = true
			d.StartIn[l+1] = true
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			if c.Hdoc != nil {
				span(c.Hdoc.Pos(), c.Hdoc.End(), true)
			}
		case *syntax.SglQuoted:
			span(c.Pos(), c.End(), false)
		case *syntax.DblQuoted:
			span(c.Pos(), c.End(), false)
		}
		return true
	})
	return d
}

// ComplexityLanguages maps the commands that run a program in another
// language to that language, and the option that introduces the program
// ("" when it is the first operand).
var ComplexityLanguages = map[string][2]string{
	"awk": {"awk", ""}, "gawk": {"awk", ""}, "mawk": {"awk", ""}, "nawk": {"awk", ""},
	"sed": {"sed", ""}, "jq": {"jq", ""},
	"perl": {"perl", "-e"}, "python": {"python", "-c"}, "python3": {"python", "-c"},
	"ruby": {"ruby", "-e"}, "node": {"node", "-e"}, "php": {"php", "-r"},
}

// ComplexityStdinInterpreter returns the language of a call to an
// interpreter that reads its program on its standard input (python3 -,
// node, perl with no file), or "".
func ComplexityStdinInterpreter(c *syntax.CallExpr) string {
	name, args := Command(c)
	lang, ok := ComplexityLanguages[name]
	if !ok || lang[1] == "" {
		return ""
	}
	for _, w := range args {
		v, isStatic := Static(w)
		if !isStatic || v == lang[1] || v == "-m" || (v != "-" && !strings.HasPrefix(v, "-")) {
			return "" // a program in an argument, a module, a file
		}
	}
	return lang[0]
}

// ComplexityHeredocLines returns the number of lines of a heredoc body.
func ComplexityHeredocLines(in *Inspector, r *syntax.Redirect) int {
	body := string(in.Src[r.Hdoc.Pos().Offset():r.Hdoc.End().Offset()])
	return strings.Count(body, "\n")
}

// SecurityhostWordText returns a word as the script spells it.
func SecurityhostWordText(w *syntax.Word) string {
	var b strings.Builder
	syntax.NewPrinter().Print(&b, w)
	return b.String()
}

// DeadcodeSourceCall is a source x or . x that loads a file of the
// project, at its offset in the file that runs it.
type DeadcodeSourceCall struct {
	Offset uint
	File   *ProjectFile
}

// DeadcodeSourceCalls returns, for every file, the source x and . x it runs
// that load files of the project, in source order, matched on the literal
// end of the path ("${dir}/lib/log.sh" matches lib/log.sh). When several
// files match and one is at that path beside the file, it is that one.
func DeadcodeSourceCalls(files []*ProjectFile) map[*ProjectFile][]DeadcodeSourceCall {
	out := map[*ProjectFile][]DeadcodeSourceCall{}
	for _, f := range files {
		syntax.Walk(f.Tree, func(n syntax.Node) bool {
			c, ok := n.(*syntax.CallExpr)
			if !ok || len(c.Args) < 2 {
				return true
			}
			if name, _ := Static(c.Args[0]); name != "source" && name != "." {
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
				out[f] = append(out[f], DeadcodeSourceCall{c.Pos().Offset(), g})
			}
			return true
		})
	}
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

// DeadcodeCall returns the name and the arguments of a plain call
// statement, or "".
func DeadcodeCall(s *syntax.Stmt) (string, []*syntax.Word) {
	if s == nil || s.Negated || s.Background || len(s.Redirs) > 0 {
		return "", nil
	}
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Assigns) > 0 || len(c.Args) == 0 {
		return "", nil
	}
	name, _ := Static(c.Args[0])
	return name, c.Args[1:]
}

// DeadcodeBody returns the statements of a function body: { … } or ( … ).
func DeadcodeBody(fn *syntax.FuncDecl) []*syntax.Stmt {
	switch c := fn.Body.Cmd.(type) {
	case *syntax.Block:
		return c.Stmts
	case *syntax.Subshell:
		return c.Stmts
	}
	return []*syntax.Stmt{fn.Body}
}

// DeadcodeNoop reports whether a statement does nothing: `:` or `true`,
// with no argument, redirection or assignment.
func DeadcodeNoop(s *syntax.Stmt) bool {
	if s.Negated || s.Background || len(s.Redirs) > 0 {
		return false
	}
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Assigns) > 0 || len(c.Args) != 1 {
		return false
	}
	name, _ := Static(c.Args[0])
	return name == ":" || name == "true"
}

// SecuritynetOptionValue returns the text of the value of a short option
// (-p 'Password: ', or glued: -p'Password: '), or "".
func SecuritynetOptionValue(args []*syntax.Word, values string, letter byte) string {
	for i := 0; i < len(args); i++ {
		v, ok := Static(args[i])
		if !ok || v == "--" || !strings.HasPrefix(v, "-") || len(v) < 2 {
			if v == "--" {
				return ""
			}
			continue
		}
		for j := 1; j < len(v); j++ {
			if strings.IndexByte(values, v[j]) < 0 {
				continue
			}
			value := v[j+1:]
			if j == len(v)-1 && i+1 < len(args) {
				i++
				value = SecuritynetText(args[i])
			}
			if v[j] == letter {
				return value
			}
			break
		}
	}
	return ""
}

// SecuritynetText returns the text of a word, each expansion written $.
func SecuritynetText(w *syntax.Word) string {
	var b strings.Builder
	var parts func(ps []syntax.WordPart)
	parts = func(ps []syntax.WordPart) {
		for _, part := range ps {
			switch p := part.(type) {
			case *syntax.Lit:
				b.WriteString(p.Value)
			case *syntax.SglQuoted:
				b.WriteString(p.Value)
			case *syntax.DblQuoted:
				parts(p.Parts)
			default:
				b.WriteString("$")
			}
		}
	}
	parts(w.Parts)
	return b.String()
}

// SecuritynetHasWord reports whether one of the arguments is word.
func SecuritynetHasWord(args []*syntax.Word, word string) bool {
	for _, w := range args {
		if v, _ := Static(w); v == word {
			return true
		}
	}
	return false
}

// SecuritynetCalls calls visit on every simple command of the tree, with
// the name of the command it runs past the wrappers (sudo, env…) and its
// arguments.
func SecuritynetCalls(tree *syntax.File, visit func(c *syntax.CallExpr, name string, args []*syntax.Word)) {
	syntax.Walk(tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			name, args := Command(c)
			visit(c, name, args)
		}
		return true
	})
}

// SecuritynetOption returns the argument that gives one of the short
// options in letters (alone or grouped: -sSk) or one of the long options
// (--insecure, or --insecure=…), or nil. values lists the short options
// followed by a value: the rest of their group, or the next argument, is
// that value, not options.
func SecuritynetOption(args []*syntax.Word, values, letters string, long ...string) *syntax.Word {
	for i := 0; i < len(args); i++ {
		v, ok := Static(args[i])
		if !ok || v == "--" {
			if v == "--" {
				return nil
			}
			continue
		}
		if strings.HasPrefix(v, "--") {
			for _, l := range long {
				if v == l || strings.HasPrefix(v, l+"=") {
					return args[i]
				}
			}
			continue
		}
		if !strings.HasPrefix(v, "-") || len(v) < 2 {
			continue
		}
		for j := 1; j < len(v); j++ {
			if strings.IndexByte(letters, v[j]) >= 0 {
				return args[i]
			}
			if strings.IndexByte(values, v[j]) >= 0 {
				if j == len(v)-1 {
					i++ // the value is the next argument
				}
				break
			}
		}
	}
	return nil
}

// LogicLiteralTest reports whether a [[ ]] expression has only literal
// operands.
func LogicLiteralTest(x syntax.TestExpr) bool {
	switch t := x.(type) {
	case *syntax.Word:
		_, ok := Static(t)
		return ok
	case *syntax.UnaryTest:
		switch t.Op {
		case syntax.TsNempStr, syntax.TsEmpStr, syntax.TsNot:
			return LogicLiteralTest(t.X)
		}
		return false // file tests read the disk
	case *syntax.BinaryTest:
		switch t.Op {
		case syntax.TsNewer, syntax.TsOlder, syntax.TsDevIno:
			return false
		}
		return LogicLiteralTest(t.X) && LogicLiteralTest(t.Y)
	case *syntax.ParenTest:
		return LogicLiteralTest(t.X)
	}
	return false
}

// LogicLiteralArithm reports whether an arithmetic expression only holds
// numbers.
func LogicLiteralArithm(x syntax.ArithmExpr) bool {
	switch a := x.(type) {
	case *syntax.Word:
		v, ok := Static(a)
		return ok && v != "" && strings.Trim(v, "0123456789") == ""
	case *syntax.BinaryArithm:
		if IsArithmAssign(a.Op) {
			return false
		}
		return LogicLiteralArithm(a.X) && LogicLiteralArithm(a.Y)
	case *syntax.UnaryArithm:
		if a.Op == syntax.Inc || a.Op == syntax.Dec {
			return false
		}
		return LogicLiteralArithm(a.X)
	case *syntax.ParenArithm:
		return LogicLiteralArithm(a.X)
	}
	return false
}

func LogicUnparen(x syntax.ArithmExpr) syntax.ArithmExpr {
	for {
		p, ok := x.(*syntax.ParenArithm)
		if !ok {
			return x
		}
		x = p.X
	}
}

// LogicPlainExpansionOf returns the name of the variable a word expands, if
// it is only that: $x, ${x}, "$x", "${x}". Otherwise "".
func LogicPlainExpansionOf(w *syntax.Word) string {
	if len(w.Parts) != 1 {
		return ""
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok {
		if len(dq.Parts) != 1 {
			return ""
		}
		part = dq.Parts[0]
	}
	p, ok := part.(*syntax.ParamExp)
	if !ok || p.Param == nil || p.Excl || p.Length || p.Width || p.Index != nil || p.Slice != nil || p.Repl != nil || p.Exp != nil {
		return ""
	}
	return p.Param.Value
}

// LogicStable reports whether evaluating a node twice gives the same value:
// no command substitution, no $RANDOM, no assignment or increment.
func LogicStable(node syntax.Node) bool {
	stable := true
	syntax.Walk(node, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.CmdSubst, *syntax.ProcSubst:
			stable = false
		case *syntax.UnaryArithm:
			if x.Op == syntax.Inc || x.Op == syntax.Dec {
				stable = false
			}
		case *syntax.BinaryArithm:
			if IsArithmAssign(x.Op) {
				stable = false
			}
		case *syntax.ParamExp:
			if x.Param != nil && (x.Param.Value == "RANDOM" || x.Param.Value == "SRANDOM" || x.Param.Value == "SECONDS") {
				stable = false
			}
		case *syntax.Word:
			if x.Lit() == "RANDOM" || x.Lit() == "SRANDOM" {
				stable = false // (( RANDOM - RANDOM ))
			}
		}
		return stable
	})
	return stable
}

func LogicPureStmt(s *syntax.Stmt) bool {
	if s.Background || len(s.Redirs) > 0 {
		return false
	}
	switch c := s.Cmd.(type) {
	case *syntax.BinaryCmd:
		if c.Op != syntax.AndStmt && c.Op != syntax.OrStmt {
			return false
		}
		return LogicPureStmt(c.X) && LogicPureStmt(c.Y)
	case *syntax.TestClause, *syntax.ArithmCmd:
	case *syntax.CallExpr:
		if len(c.Args) == 0 || len(c.Assigns) > 0 {
			return false
		}
		if name, _ := Static(c.Args[0]); name != "[" && name != "test" {
			return false
		}
	default:
		return false
	}
	// No $( … ), increment, assignment or $RANDOM, also bare in (( )).
	return LogicStable(s)
}

// LogicPrint prints nodes canonically, comments aside: two pieces of code
// that print alike do the same thing, whatever their layout.
func LogicPrint(nodes ...syntax.Node) string {
	var b bytes.Buffer
	printer := syntax.NewPrinter()
	for _, n := range nodes {
		switch x := n.(type) {
		case *syntax.Stmt:
			copied := *x
			copied.Comments = nil
			n = &copied
		case syntax.TestExpr:
			n = &syntax.TestClause{X: x} // the printer prints no bare test
		case syntax.ArithmExpr:
			if _, word := x.(*syntax.Word); !word {
				n = &syntax.ArithmCmd{X: x} // nor a bare arithmetic expression
			}
		}
		printer.Print(&b, n)
		b.WriteByte('\n')
	}
	return b.String()
}

func LogicPrintStmts(stmts []*syntax.Stmt) string {
	nodes := make([]syntax.Node, len(stmts))
	for i, s := range stmts {
		nodes[i] = s
	}
	return LogicPrint(nodes...)
}

// lineIsElse reports whether an if clause is the elif or else of a chain:
// its keyword is not "if".
func LogicIsElse(src []byte, c *syntax.IfClause) bool {
	off := int(c.Position.Offset())
	return off < len(src) && !strings.HasPrefix(string(src[off:]), "if")
}

// LogicRedirectsStdout reports whether a statement sends its standard
// output elsewhere: to stderr, a file, or /dev/null.
func LogicRedirectsStdout(s *syntax.Stmt) bool {
	for _, r := range s.Redirs {
		fd := "1"
		if r.N != nil {
			fd = r.N.Value
		}
		switch r.Op {
		case syntax.RdrOut, syntax.AppOut, syntax.DplOut, syntax.RdrAll, syntax.AppAll, syntax.RdrClob:
			if fd == "1" || r.Op == syntax.RdrAll || r.Op == syntax.AppAll {
				return true
			}
		}
	}
	return false
}

// ConventionsFirstWord returns the first word of a call, or nil.
func ConventionsFirstWord(c *syntax.CallExpr) *syntax.Word {
	if len(c.Args) == 0 {
		return nil
	}
	return c.Args[0]
}

// conventionsSetup are the top-level commands that set a script up rather
// than do its work.
var conventionsSetup = map[string]bool{"set": true, "shopt": true, "trap": true, "source": true, ".": true, "umask": true, "readonly": true, "export": true, "declare": true, "typeset": true, ":": true}

// ConventionsRuns reports whether a top-level statement does work: anything
// but a function definition, an assignment or a setup command.
func ConventionsRuns(s *syntax.Stmt) bool {
	switch c := s.Cmd.(type) {
	case *syntax.FuncDecl, *syntax.DeclClause:
		return false
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return false // an assignment
		}
		name, _ := Static(c.Args[0])
		return !conventionsSetup[name]
	}
	return true
}

// ConventionsDeclFlags returns the option letters of a declaration:
// "ri" for declare -r -i.
func ConventionsDeclFlags(d *syntax.DeclClause) string {
	var b strings.Builder
	for _, a := range d.Args {
		if a.Name != nil || !a.Naked {
			continue
		}
		if v, ok := Static(a.Value); ok && strings.HasPrefix(v, "-") {
			b.WriteString(v[1:])
		}
	}
	return b.String()
}

// SetOptions applies the arguments of set (or of a shebang) to on:
// -e, -u, -o name, and their + forms that turn them off.
func SetOptions(args []string, on map[string]bool) {
	letters := map[byte]string{'e': "errexit", 'u': "nounset"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if len(arg) < 2 || (arg[0] != '-' && arg[0] != '+') || arg == "--" {
			continue
		}
		enable := arg[0] == '-'
		for j := 1; j < len(arg); j++ {
			if name, ok := letters[arg[j]]; ok {
				on[name] = enable
			}
			if arg[j] == 'o' && i+1 < len(args) {
				on[args[i+1]] = enable
				i++
				break
			}
		}
	}
}

func IsArithmAssign(op syntax.BinAritOperator) bool {
	switch op {
	case syntax.Assgn, syntax.AddAssgn, syntax.SubAssgn, syntax.MulAssgn, syntax.QuoAssgn, syntax.RemAssgn,
		syntax.AndAssgn, syntax.OrAssgn, syntax.XorAssgn, syntax.ShlAssgn, syntax.ShrAssgn,
		syntax.AndBoolAssgn, syntax.OrBoolAssgn, syntax.XorBoolAssgn, syntax.PowAssgn:
		return true
	}
	return false
}

// AssignedBy returns the arguments of a builtin that name the variables it
// assigns: read a b, read -a arr, mapfile lines, printf -v out, getopts
// spec opt.
func AssignedBy(builtin string, args []*syntax.Word) []*syntax.Word {
	switch builtin {
	case "read":
		return OptionNames(args, "adinNptu", "a", true)
	case "mapfile", "readarray":
		return OptionNames(args, "dnOsuCc", "", true)
	case "printf":
		return OptionNames(args, "v", "v", false)
	case "getopts":
		if len(args) >= 2 {
			return args[1:2]
		}
	}
	return nil
}

// OptionNames parses the options of a builtin. withValue lists the options
// followed by a value; the value of the options in names is a variable
// name. With operands, the arguments after the options are variable names
// too (read a b).
func OptionNames(args []*syntax.Word, withValue, names string, operands bool) []*syntax.Word {
	var out []*syntax.Word
	for i := 0; i < len(args); i++ {
		arg, ok := Static(args[i])
		if !ok {
			continue
		}
		if arg == "--" {
			if operands {
				out = append(out, args[i+1:]...)
			}
			break
		}
		if !strings.HasPrefix(arg, "-") || len(arg) < 2 {
			if operands {
				out = append(out, args[i])
			}
			continue
		}
		for j := 1; j < len(arg); j++ {
			opt := arg[j]
			if !strings.ContainsRune(withValue, rune(opt)) {
				continue
			}
			// The value is the rest of the argument, or the next one.
			// A glued value (-vname) is not a word of its own: skip it.
			if j == len(arg)-1 && i+1 < len(args) {
				i++
				if strings.ContainsRune(names, rune(opt)) {
					out = append(out, args[i])
				}
			}
			break
		}
	}
	return out
}

// Shells read the code to run on their standard input.
var Shells = map[string]bool{"sh": true, "bash": true, "zsh": true, "dash": true, "ksh": true, "mksh": true, "ash": true}

// Downloaders fetch a URL.
var Downloaders = map[string]bool{"curl": true, "wget": true, "fetch": true}

// DashC returns the code a shell runs with -c, or nil.
func DashC(args []*syntax.Word) *syntax.Word {
	for i, w := range args {
		v, ok := Static(w)
		if !ok || !strings.HasPrefix(v, "-") || v == "-" || v == "--" {
			return nil
		}
		if !strings.HasPrefix(v, "--") && strings.Contains(v, "c") && i+1 < len(args) {
			return args[i+1]
		}
	}
	return nil
}

// Pipeline returns the stages of a Pipeline, and marks its inner pipes.
func Pipeline(c *syntax.BinaryCmd, inner map[*syntax.BinaryCmd]bool) []*syntax.Stmt {
	var out []*syntax.Stmt
	var visit func(s *syntax.Stmt)
	visit = func(s *syntax.Stmt) {
		if b, ok := s.Cmd.(*syntax.BinaryCmd); ok && (b.Op == syntax.Pipe || b.Op == syntax.PipeAll) {
			inner[b] = true
			visit(b.X)
			visit(b.Y)
			return
		}
		out = append(out, s)
	}
	visit(c.X)
	visit(c.Y)
	return out
}

func Downloads(s *syntax.Stmt) bool {
	call, ok := s.Cmd.(*syntax.CallExpr)
	if !ok {
		return false
	}
	name, _ := Command(call)
	return Downloaders[name]
}

// PublicDirs are writable by every user.
var PublicDirs = []string{"/tmp/", "/var/tmp/", "/dev/shm/"}

func FirstField(s string) string {
	if i := strings.IndexAny(s, " \t\n"); i >= 0 {
		return s[:i]
	}
	return s
}

// SecretName matches the variables that hold a secret: DB_PASSWORD,
// GITHUB_TOKEN, api_key… but not TOKEN_FILE or PASSWORD_URL, nor passwd,
// which is /etc/passwd far more often than a password.
var SecretName = regexp.MustCompile(`(?i)(^|_)(password|passphrase|secret|token|api_?key|access_?key|secret_?key|private_?key|client_?secret|credentials?)$`)

// SecretOption matches an option given a secret: --password=…, --token=….
var SecretOption = regexp.MustCompile(`(?i)^--?(password|passwd|passphrase|secret|token|api-?key|access-?key|secret-?key|client-?secret)=(.+)$`)

// SecretValues match the formats of well-known credentials.
var SecretValues = []struct {
	Name string
	Re   *regexp.Regexp
}{
	{"an AWS access key", regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"a GitHub token", regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{22,})\b`)},
	{"a GitLab token", regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`)},
	{"a Slack token", regexp.MustCompile(`\bxox[abposr]-[A-Za-z0-9-]{10,}`)},
	{"a Google API key", regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}`)},
	{"a Stripe key", regexp.MustCompile(`\b[sr]k_live_[0-9A-Za-z]{20,}`)},
	{"an Anthropic API key", regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{20,}`)},
	{"a private key", regexp.MustCompile(`-----BEGIN ([A-Z]+ )*PRIVATE KEY-----`)},
	{"a password in a URL", regexp.MustCompile(`\b[a-z][a-z0-9+.-]*://[^/\s:@$]+:[^/\s@$]+@`)},
}

// AllComments returns the comments of a tree, in source order.
func AllComments(tree *syntax.File) []*syntax.Comment {
	seen := map[uint]bool{}
	var out []*syntax.Comment
	keep := func(c *syntax.Comment) {
		if !seen[c.Hash.Offset()] {
			seen[c.Hash.Offset()] = true
			out = append(out, c)
		}
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.Comment); ok {
			keep(c)
		}
		return true
	})
	// Comments after the last statement are not always reached by Walk.
	for i := range tree.Last {
		keep(&tree.Last[i])
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Hash.Offset() < out[j].Hash.Offset() })
	return out
}

// Todo matches the markers of unfinished work in a comment.
var Todo = regexp.MustCompile(`\b(TODO|FIXME|XXX|HACK)\b`)

// IsDirective reports whether a comment is a directive, not prose:
// # shellcheck disable=SC2086, # bashq…, # vim: …, # -*- … -*-.
func IsDirective(text string) bool {
	t := strings.TrimSpace(text)
	for _, p := range []string{"shellcheck ", "bashq-", "bashx-", "no-mutate", "vim:", "vi:", "-*-", "noqa", "nolint"} {
		if strings.HasPrefix(t, p) {
			return true
		}
	}
	return false
}

// FunctionLocation is where a measure of a function is reported: its
// range, or for the code outside functions, the line of its first
// increment (line 1 when it has none). The path is left to AddFinding.
func FunctionLocation(fn *metrics.Function) Location {
	if fn.Name == metrics.TopLevel {
		loc := Location{Line: 1}
		if len(fn.Increments) > 0 {
			loc.Line = fn.Increments[0].Line
		}
		return loc
	}
	return Location{Line: fn.Line, EndLine: fn.EndLine}
}

// OwnLineComments returns the comments alone on their line, by line, with
// their text. The shebang is not one.
func OwnLineComments(in *Inspector) map[int]string {
	own := map[int]string{}
	for _, c := range AllComments(in.Tree) {
		line := int(c.Hash.Line())
		if line == 1 && strings.HasPrefix(c.Text, "!") {
			continue // the shebang
		}
		if line <= len(in.Lines) && strings.TrimSpace(in.Lines[line-1][:c.Hash.Col()-1]) == "" {
			own[line] = c.Text
		}
	}
	return own
}
