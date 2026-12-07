package undefinedfunction

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "undefined-function",
		Summary:        "a function is called that no file defines",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(undefinedFunctionCheck)
}

// undefinedFunctionName matches a command name in a namespace, ns::name or
// a::b::c: no program on the PATH is named so, only functions are.
var undefinedFunctionName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*(::[A-Za-z0-9_.-]+)+$`)

// undefinedFunctionToken splits literal text into the words that could
// name a function.
var undefinedFunctionToken = regexp.MustCompile(`[A-Za-z0-9_.:-]+`)

// undefinedFunctionPlaceholder stands for an expansion in the code of a trap
// or an eval string: a command name that holds it is built at run time.
const undefinedFunctionPlaceholder = "${__bashq}"

// undefinedFunctionNoDefs are the commands an eval of a command's output
// may start with and still define no function: eval set -- "$(getopt …)".
var undefinedFunctionNoDefs = map[string]bool{
	"set": true, "export": true, "local": true, "declare": true, "typeset": true,
	"readonly": true, "unset": true, "echo": true, "printf": true,
}

// undefinedFunctionCall is a namespaced command name a file runs, where.
type undefinedFunctionCall struct {
	file      *check.ProjectFile
	name      string
	line, col int
}

// undefinedFunctionAt maps the positions of a tree onto its file: the
// file's own tree, or the code of a string that starts at line, col.
type undefinedFunctionAt struct {
	line, col int
	// exact: the code is the text of the file, so its positions map one to
	// one; otherwise (expansions replaced) every position is the string's.
	exact bool
}

func (a undefinedFunctionAt) of(p syntax.Pos) (int, int) {
	switch {
	case !a.exact:
		return a.line, a.col
	case p.Line() == 1:
		return a.line, a.col + int(p.Col()) - 1
	default:
		return a.line + int(p.Line()) - 1, int(p.Col())
	}
}

// undefinedFunctionScan is what the rule reads in the files of a run.
type undefinedFunctionScan struct {
	// runsArg holds the functions that run their Nth argument as a
	// command (retry 3 deploy::fetch), and N.
	runsArg map[string]int
	// defined holds the names of the functions defined.
	defined map[string]bool
	// mentioned holds the words written outside a command position: in an
	// argument, a string, a heredoc.
	mentioned map[string]bool
	// generated match the names a string defines at run time:
	// eval "ns::get_${k}() { …; }".
	generated []*regexp.Regexp
	calls     []undefinedFunctionCall
	// sources holds the paths each file sources; evals the files that eval
	// a command's output.
	sources map[*check.ProjectFile][]*syntax.Word
	evals   map[*check.ProjectFile]bool
	// handler: a file defines command_not_found_handle, which runs instead
	// of failing.
	handler bool
}

// undefinedFunctionCheck reports a call to a namespaced function (ns::name)
// that no analysed file defines, when the namespace is the project's: some
// function ns::… is defined. See rules/undefined-function/README.md for what keeps it silent.
func undefinedFunctionCheck(p *check.Workspace) {
	if !p.On("undefined-function") {
		return
	}
	sc := &undefinedFunctionScan{
		runsArg: undefinedFunctionRunners(p.Files), defined: map[string]bool{}, mentioned: map[string]bool{},
		sources: map[*check.ProjectFile][]*syntax.Word{}, evals: map[*check.ProjectFile]bool{},
	}
	for _, f := range p.Files {
		sc.scan(f, f.Tree, undefinedFunctionAt{line: 1, col: 1, exact: true})
	}
	if sc.handler {
		return
	}
	open := undefinedFunctionOpen(p.Files, sc)
	// owned holds the project's namespaces: a and a::b for a::b::c.
	owned := map[string]bool{}
	for name := range sc.defined {
		parts := strings.Split(name, "::")
		for i := 1; i < len(parts); i++ {
			owned[strings.Join(parts[:i], "::")] = true
		}
	}
	for _, c := range sc.calls {
		ns := c.name[:strings.LastIndex(c.name, "::")]
		if sc.defined[c.name] || sc.mentioned[c.name] || !owned[ns] || open[c.file] || sc.isGenerated(c.name) {
			continue
		}
		msg := c.name + " is not defined in any file analysed: the call fails with command not found"
		if near := undefinedFunctionClosest(c.name, ns, sc.defined); near != "" {
			msg = fmt.Sprintf("%s is not defined in any file: the call fails with command not found; did you mean %s?", c.name, near)
		}
		p.Add(c.file, "undefined-function", c.line, c.col, 1, msg)
	}
}

// scan reads a tree of a file: the file's own, or the code of a trap or an
// eval string, whose positions at maps onto the file.
func (sc *undefinedFunctionScan) scan(f *check.ProjectFile, tree syntax.Node, at undefinedFunctionAt) {
	// calls holds the literal parts of the words read as code (a command
	// name, a callback, a trap string): they are no mentions.
	calls := map[syntax.Node]bool{}
	asCode := func(w *syntax.Word) {
		for _, part := range w.Parts {
			switch q := part.(type) {
			case *syntax.Lit, *syntax.SglQuoted:
				calls[q] = true
			case *syntax.DblQuoted:
				for _, inner := range q.Parts {
					if lit, ok := inner.(*syntax.Lit); ok {
						calls[lit] = true
					}
				}
			}
		}
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			for _, name := range append([]*syntax.Lit{c.Name}, c.Names...) {
				if name != nil {
					sc.defined[name.Value] = true
					sc.handler = sc.handler || name.Value == "command_not_found_handle"
				}
			}
		case *syntax.CallExpr:
			sc.call(f, c, at, asCode)
		case *syntax.Word:
			sc.generated = append(sc.generated, undefinedFunctionGenerated(c)...)
		case *syntax.Lit:
			if !calls[c] {
				sc.mention(c.Value)
			}
		case *syntax.SglQuoted:
			if !calls[c] {
				sc.mention(c.Value)
			}
		}
		return true
	})
}

// mention records the names a literal text holds.
func (sc *undefinedFunctionScan) mention(text string) {
	for _, tok := range undefinedFunctionToken.FindAllString(text, -1) {
		sc.mentioned[tok] = true
		sc.mentioned[strings.TrimRight(tok, ".:-")] = true
	}
}

// call reads a command: its name, the file it sources, the code of a trap
// or an eval, the callback it passes. An alias (alias ns::x=…) needs nothing:
// its name is a mention.
func (sc *undefinedFunctionScan) call(f *check.ProjectFile, c *syntax.CallExpr, at undefinedFunctionAt, asCode func(*syntax.Word)) {
	if len(c.Args) == 0 {
		return
	}
	asCode(c.Args[0])
	name, ok := check.Static(c.Args[0])
	if !ok {
		return
	}
	if undefinedFunctionName.MatchString(name) {
		sc.add(f, name, c.Args[0].Pos(), at)
	}
	args := c.Args[1:]
	switch name {
	case "source", ".":
		if len(args) > 0 {
			if v, _ := check.Static(args[0]); v == "--" {
				args = args[1:]
			}
		}
		if len(args) > 0 {
			sc.sources[f] = append(sc.sources[f], args[0])
		}
	case "trap":
		if action := undefinedFunctionTrapAction(args); action != nil {
			sc.code(f, []*syntax.Word{action}, at, asCode)
		}
	case "eval":
		if undefinedFunctionEvalsOutput(args) {
			sc.evals[f] = true
		}
		sc.code(f, args, at, asCode)
	default:
		k := sc.runsArg[name]
		if k == 0 || k > len(args) {
			return
		}
		for _, w := range args[:k-1] {
			if !undefinedFunctionOneArg(w) {
				return
			}
		}
		if cb, ok := check.Static(args[k-1]); ok && undefinedFunctionName.MatchString(cb) {
			asCode(args[k-1])
			sc.add(f, cb, args[k-1].Pos(), at)
		}
	}
}

// add records a call at a position of a tree.
func (sc *undefinedFunctionScan) add(f *check.ProjectFile, name string, pos syntax.Pos, at undefinedFunctionAt) {
	line, col := at.of(pos)
	sc.calls = append(sc.calls, undefinedFunctionCall{f, name, line, col})
}

// code reads the code the words of a trap or an eval hold, as the shell
// runs it: their calls are calls, their definitions definitions. Code that
// does not parse is left to the mentions.
func (sc *undefinedFunctionScan) code(f *check.ProjectFile, words []*syntax.Word, at undefinedFunctionAt, asCode func(*syntax.Word)) {
	text, exact := undefinedFunctionCode(words)
	if strings.TrimSpace(text) == "" {
		return
	}
	tree, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(text), "")
	if err != nil {
		return
	}
	for _, w := range words {
		asCode(w)
	}
	line, col := at.of(words[0].Pos())
	inner := undefinedFunctionAt{line: line, col: col, exact: exact && at.exact}
	if inner.exact {
		switch q := words[0].Parts[0].(type) {
		case *syntax.SglQuoted:
			inner.col += 1 + undefinedFunctionBoolInt(q.Dollar)
		case *syntax.DblQuoted:
			inner.col += 1 + undefinedFunctionBoolInt(q.Dollar)
		}
	}
	sc.scan(f, tree, inner)
}

// undefinedFunctionBoolInt is 1 for true, 0 for false.
func undefinedFunctionBoolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// isGenerated reports whether a string defines name at run time.
func (sc *undefinedFunctionScan) isGenerated(name string) bool {
	for _, re := range sc.generated {
		if re.MatchString(name) {
			return true
		}
	}
	return false
}

// undefinedFunctionCode returns the code words hold once the shell has
// joined them, each expansion replaced by a placeholder. exact reports that
// the code is the text of the file: one word of one part, no expansion.
func undefinedFunctionCode(words []*syntax.Word) (string, bool) {
	var b strings.Builder
	exact := len(words) == 1 && len(words[0].Parts) == 1
	var parts func([]syntax.WordPart)
	parts = func(ps []syntax.WordPart) {
		for _, part := range ps {
			switch q := part.(type) {
			case *syntax.Lit:
				b.WriteString(q.Value)
			case *syntax.SglQuoted:
				b.WriteString(q.Value)
			case *syntax.DblQuoted:
				parts(q.Parts)
			default:
				b.WriteString(undefinedFunctionPlaceholder)
				exact = false
			}
		}
	}
	for i, w := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		parts(w.Parts)
	}
	return b.String(), exact
}

// undefinedFunctionTrapAction returns the action of a trap command, or nil
// when it has none: trap -p, trap - INT (reset), trap INT.
func undefinedFunctionTrapAction(args []*syntax.Word) *syntax.Word {
	if len(args) > 0 {
		if v, _ := check.Static(args[0]); v == "--" {
			args = args[1:]
		}
	}
	if len(args) < 2 {
		return nil
	}
	if v, ok := check.Static(args[0]); ok && strings.HasPrefix(v, "-") {
		return nil
	}
	return args[0]
}

// undefinedFunctionEvalsOutput reports whether an eval runs the output of a
// command, code bashq cannot see: an argument that is a $( … ) alone, eval
// "$(tool init)". A $( … ) inside code written in the file (eval "f() {
// $(printf %q "$path"); }") gives a value, not the code. An eval that
// starts with set, export, local… (eval set -- "$(getopt …)") defines no
// function.
func undefinedFunctionEvalsOutput(args []*syntax.Word) bool {
	if len(args) == 0 {
		return false
	}
	if first := strings.Fields(check.Prefix(args[0])); len(first) > 0 && undefinedFunctionNoDefs[first[0]] {
		return false
	}
	for _, w := range args {
		parts := w.Parts
		if len(parts) == 1 {
			if dq, ok := parts[0].(*syntax.DblQuoted); ok {
				parts = dq.Parts
			}
		}
		if len(parts) == 1 {
			if _, ok := parts[0].(*syntax.CmdSubst); ok {
				return true
			}
		}
	}
	return false
}

// undefinedFunctionGenerated returns the patterns of the names a word
// defines with an expansion in them, when they hold a literal ::
// ("ns::get_${k}() {", "function ${ns}::run {"): ^ns::get_.*$. A name all
// expansion ("${name}() {") is the mentions' to catch: its value is
// written somewhere.
func undefinedFunctionGenerated(w *syntax.Word) []*regexp.Regexp {
	var out []*regexp.Regexp
	var name strings.Builder // the name being read, as a pattern
	literal, expanded := "", false
	prev := "" // the literal text of the name before it
	end := func() {
		if name.Len() > 0 {
			prev = literal
		}
		name.Reset()
		literal, expanded = "", false
	}
	defines := func() {
		if expanded && strings.Contains(literal, "::") {
			out = append(out, regexp.MustCompile("^"+name.String()+"$"))
		}
	}
	text := func(s string) {
		for i := 0; i < len(s); i++ {
			ch := s[i]
			switch {
			case ch == '_' || ch == '.' || ch == ':' || ch == '-' || ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z':
				name.WriteString(regexp.QuoteMeta(string(ch)))
				literal += string(ch)
			case ch == '(' && strings.HasPrefix(strings.TrimLeft(s[i+1:], " \t"), ")"):
				defines()
				end()
			default:
				if prev == "function" {
					defines()
				}
				end()
			}
		}
	}
	var parts func([]syntax.WordPart)
	parts = func(ps []syntax.WordPart) {
		for _, part := range ps {
			switch q := part.(type) {
			case *syntax.Lit:
				text(q.Value)
			case *syntax.SglQuoted:
				text(q.Value)
			case *syntax.DblQuoted:
				parts(q.Parts)
			default:
				name.WriteString(".*")
				expanded = true
			}
		}
	}
	parts(w.Parts)
	return out
}

// undefinedFunctionOpen returns the files that may call functions bashq
// cannot see: they, or a file they source (transitively), source a file
// that is not analysed, or eval a command's output; and the libraries (no
// shebang) that only such files source, since they run in their shell.
func undefinedFunctionOpen(files []*check.ProjectFile, sc *undefinedFunctionScan) map[*check.ProjectFile]bool {
	edges := map[*check.ProjectFile][]*check.ProjectFile{}
	sourcers := map[*check.ProjectFile][]*check.ProjectFile{}
	unknown := map[*check.ProjectFile]bool{}
	for _, f := range files {
		unknown[f] = sc.evals[f]
		for _, w := range sc.sources[f] {
			targets, ok := undefinedFunctionResolve(w, files)
			if !ok {
				unknown[f] = true
			}
			edges[f] = append(edges[f], targets...)
			for _, g := range targets {
				sourcers[g] = append(sourcers[g], f)
			}
		}
	}
	open := map[*check.ProjectFile]bool{}
	for _, f := range files {
		seen := map[*check.ProjectFile]bool{f: true}
		queue := []*check.ProjectFile{f}
		for i := 0; i < len(queue) && !open[f]; i++ {
			open[f] = unknown[queue[i]]
			for _, g := range edges[queue[i]] {
				if !seen[g] {
					seen[g] = true
					queue = append(queue, g)
				}
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, f := range files {
			if open[f] || len(sourcers[f]) == 0 || strings.HasPrefix(string(f.Src), "#!") {
				continue
			}
			all := true
			for _, s := range sourcers[f] {
				all = all && open[s]
			}
			if all {
				open[f], changed = true, true
			}
		}
	}
	return open
}

// undefinedFunctionResolve returns the analysed files a source path names,
// and false when it names none: a path built at run time ("$f",
// "$dir/$name.sh"), outside the run (/etc/os-release), or <( … ). A path
// whose literal end follows an expansion ("$(dirname "$0")/../lib/log.sh")
// names the files that end like it (lib/log.sh). The script itself ("$0",
// "${BASH_SOURCE[0]}") holds nothing new.
func undefinedFunctionResolve(w *syntax.Word, files []*check.ProjectFile) ([]*check.ProjectFile, bool) {
	if undefinedFunctionSelf(w) {
		return nil, true
	}
	path, whole := undefinedFunctionLiteralEnd(w)
	if !whole && !strings.HasPrefix(path, "/") {
		return nil, false
	}
	var out []*check.ProjectFile
	if whole && filepath.IsAbs(path) {
		for _, g := range files {
			if abs, err := filepath.Abs(g.File.Path); err == nil && abs == filepath.Clean(path) {
				out = append(out, g)
			}
		}
		return out, len(out) > 0
	}
	parts := strings.Split(filepath.ToSlash(path), "/")
	for len(parts) > 0 && (parts[0] == "" || parts[0] == "." || parts[0] == ".." || strings.HasPrefix(parts[0], "~")) {
		parts = parts[1:]
	}
	rel := strings.Join(parts, "/")
	if rel == "" {
		return nil, false
	}
	for _, g := range files {
		p := filepath.ToSlash(filepath.Clean(g.File.Path))
		if p == rel || strings.HasSuffix(p, "/"+rel) {
			out = append(out, g)
		}
	}
	return out, len(out) > 0
}

// undefinedFunctionLiteralEnd returns the literal text a word ends with,
// after its last expansion, and whether the word is all literal.
func undefinedFunctionLiteralEnd(w *syntax.Word) (string, bool) {
	var b strings.Builder
	whole := true
	var parts func([]syntax.WordPart)
	parts = func(ps []syntax.WordPart) {
		for _, part := range ps {
			switch q := part.(type) {
			case *syntax.Lit:
				b.WriteString(q.Value)
			case *syntax.SglQuoted:
				b.WriteString(q.Value)
			case *syntax.DblQuoted:
				parts(q.Parts)
			default:
				b.Reset()
				whole = false
			}
		}
	}
	parts(w.Parts)
	return b.String(), whole
}

// undefinedFunctionSelf reports whether a source path is the script itself:
// "$0", "$BASH_SOURCE", "${BASH_SOURCE[0]}".
func undefinedFunctionSelf(w *syntax.Word) bool {
	pe := undefinedFunctionParam(w)
	if pe == nil || pe.Excl || pe.Length || pe.Exp != nil || pe.Repl != nil || pe.Slice != nil || pe.Names != 0 {
		return false
	}
	switch pe.Param.Value {
	case "0":
		return pe.Index == nil
	case "BASH_SOURCE":
		if pe.Index == nil {
			return true
		}
		i, ok := pe.Index.(*syntax.Word)
		return ok && i.Lit() == "0"
	}
	return false
}

// undefinedFunctionParam returns the parameter expansion a word is made of
// alone, quoted or not: $1, "${@}"; nil otherwise.
func undefinedFunctionParam(w *syntax.Word) *syntax.ParamExp {
	parts := w.Parts
	if len(parts) == 1 {
		if dq, ok := parts[0].(*syntax.DblQuoted); ok {
			parts = dq.Parts
		}
	}
	if len(parts) != 1 {
		return nil
	}
	pe, ok := parts[0].(*syntax.ParamExp)
	if !ok || pe.Param == nil {
		return nil
	}
	return pe
}

// undefinedFunctionPositional returns N when a word is a positional
// parameter alone ("$1", ${2}), -1 for "$@", 0 otherwise.
func undefinedFunctionPositional(w *syntax.Word) int {
	pe := undefinedFunctionParam(w)
	if pe == nil || pe.Excl || pe.Length || pe.Index != nil || pe.Exp != nil || pe.Repl != nil || pe.Slice != nil || pe.Names != 0 {
		return 0
	}
	if pe.Param.Value == "@" {
		return -1
	}
	n, err := strconv.Atoi(pe.Param.Value)
	if err != nil || n < 1 {
		return 0
	}
	return n
}

// undefinedFunctionRunners returns the functions of the project that run
// one of their arguments as a command, and which one: retry() { local
// n=$1; shift; "$@"; } runs its second. A name defined several times counts
// when every definition runs the same argument.
func undefinedFunctionRunners(files []*check.ProjectFile) map[string]int {
	out := map[string]int{}
	for _, f := range files {
		for _, fn := range check.FuncDecls(f.Tree) {
			if fn.Name == nil {
				continue
			}
			k := undefinedFunctionRunsArg(fn)
			if prev, ok := out[fn.Name.Value]; ok && prev != k {
				k = 0
			}
			out[fn.Name.Value] = k
		}
	}
	return out
}

// undefinedFunctionRunsArg returns N when a function runs its Nth argument
// as a command: "$N", or "$@" after N-1 shifts, counting the shifts at the
// top of its body before it. It returns 0 when it runs none, or when the
// arguments move in a way bashq does not follow: a shift in a branch or a
// loop, set --, getopts, two different arguments run.
func undefinedFunctionRunsArg(fn *syntax.FuncDecl) int {
	var stmts []*syntax.Stmt
	switch b := fn.Body.Cmd.(type) {
	case *syntax.Block:
		stmts = b.Stmts
	case *syntax.Subshell:
		stmts = b.Stmts
	default:
		stmts = []*syntax.Stmt{fn.Body}
	}
	shifted, runs, unsure := 0, 0, false
	for _, s := range stmts {
		if n, ok := undefinedFunctionShift(s); ok {
			shifted += n
			continue
		}
		syntax.Walk(s, func(n syntax.Node) bool {
			c, ok := n.(*syntax.CallExpr)
			if _, decl := n.(*syntax.FuncDecl); decl {
				return false
			}
			if !ok || len(c.Args) == 0 {
				return true
			}
			switch name, _ := check.Static(c.Args[0]); name {
			case "shift", "getopts":
				unsure = true
			case "set":
				for _, w := range c.Args[1:] {
					if v, ok := check.Static(w); !ok || v == "--" || v == "-" || !strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "+") {
						unsure = true
					}
				}
			}
			if k := undefinedFunctionPositional(c.Args[0]); k != 0 {
				k = max(k, 1) + shifted
				if runs != 0 && runs != k {
					unsure = true
				}
				runs = k
			}
			return true
		})
	}
	if unsure {
		return 0
	}
	return runs
}

// undefinedFunctionShift returns how many parameters a statement that is a
// plain shift, or shift N, drops.
func undefinedFunctionShift(s *syntax.Stmt) (int, bool) {
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || s.Negated || s.Background || len(c.Args) == 0 || len(c.Args) > 2 {
		return 0, false
	}
	if name, _ := check.Static(c.Args[0]); name != "shift" {
		return 0, false
	}
	if len(c.Args) == 1 {
		return 1, true
	}
	v, _ := check.Static(c.Args[1])
	n, err := strconv.Atoi(v)
	return n, err == nil && n >= 0
}

// undefinedFunctionOneArg reports whether a word is exactly one argument: no
// unquoted expansion, no glob, no "$@" nor "${a[@]}".
func undefinedFunctionOneArg(w *syntax.Word) bool {
	for _, part := range w.Parts {
		switch q := part.(type) {
		case *syntax.Lit:
			if strings.ContainsAny(q.Value, "*?[") {
				return false
			}
		case *syntax.SglQuoted:
		case *syntax.DblQuoted:
			for _, inner := range q.Parts {
				if pe, ok := inner.(*syntax.ParamExp); ok && (pe.Index != nil || pe.Param != nil && pe.Param.Value == "@") {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

// undefinedFunctionClosest returns the function of namespace ns closest to
// name, when one or two edits away (Levenshtein); "" otherwise. Among the
// close ones, the closest counting a swap of two letters as one edit
// (log::wran: log::warn, not log::run), then the first in order.
func undefinedFunctionClosest(name, ns string, defined map[string]bool) string {
	best, bestSwaps, bestEdits := "", 0, 0
	for d := range defined {
		i := strings.LastIndex(d, "::")
		if i < 0 || d[:i] != ns {
			continue
		}
		edits := undefinedFunctionDistance(name, d, false)
		if edits > 2 {
			continue
		}
		swaps := undefinedFunctionDistance(name, d, true)
		if best == "" || swaps < bestSwaps || swaps == bestSwaps && (edits < bestEdits || edits == bestEdits && d < best) {
			best, bestSwaps, bestEdits = d, swaps, edits
		}
	}
	return best
}

// undefinedFunctionDistance is the edit distance of two names: the fewest
// insertions, deletions and substitutions from one to the other
// (Levenshtein), and with swaps, swaps of two letters side by side.
func undefinedFunctionDistance(a, b string, swaps bool) int {
	ra, rb := []rune(a), []rune(b)
	d := make([][]int, len(ra)+1)
	for i := range d {
		d[i] = make([]int, len(rb)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if swaps && i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(ra)][len(rb)]
}
