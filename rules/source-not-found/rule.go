package sourcenotfound

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/discover"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "source-not-found",
		Summary:        "a file sourced from the script's directory does not exist",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(sourceNotFound)
}

// sourceNotFound reports source and . of a file anchored to the script's
// own directory ("${BASH_SOURCE%/*}/lib/log.sh", "$(dirname "$0")/x.sh",
// "$SCRIPT_DIR/x.sh" with SCRIPT_DIR set once from one of these) that does
// not exist next to the script on disk.
//
// It gives the benefit of the doubt to a file the script tests, creates
// or mentions elsewhere, to a source whose failure is handled, and to
// files that are not meant to be in the repository: hidden files (.env,
// .venv), a virtualenv's activate, node_modules, a file with a template
// next to it (config.sh.example), git-ignored files, files outside the
// repository, and files in an empty directory (a submodule not checked
// out).
func sourceNotFound(in *check.Inspector) {
	if !in.On("source-not-found") {
		return
	}
	// Only a script of its own on disk has a directory: not a snippet of a
	// workflow (ci.yml#jobs.build), and not a symlink, which may be run
	// from the directory of the link.
	info, err := os.Lstat(in.File.Path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	self, err := filepath.Abs(in.File.Path)
	if err != nil {
		return
	}
	shebang := len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!")
	s := sourceNotFoundScan(in.Tree)
	r := &sourceNotFoundResolver{self: self, dollar0: shebang, library: !shebang, vars: s.vars, visiting: map[string]bool{}}
	// A file the script sources may set the variables the script built
	// its paths with: SCRIPT_DIR, set again by lib/common.sh. They are not
	// followed.
	clobbered := map[string]bool{}
	for _, src := range s.sources {
		if v, ok := r.word(src.word, int(src.word.Pos().Offset()), src.scope); ok {
			if code, err := os.ReadFile(v.path); err == nil {
				for _, m := range sourceNotFoundAssignment.FindAllSubmatch(code, -1) {
					clobbered[string(m[1])] = true
				}
			}
		}
	}
	r.clobbered = clobbered
	for _, src := range s.sources {
		if src.checked {
			continue
		}
		v, ok := r.word(src.word, int(src.word.Pos().Offset()), src.scope)
		if !ok {
			continue
		}
		if _, err := os.Stat(v.path); !sourceNotFoundMissing(err) {
			continue
		}
		shown := sourceNotFoundShown(filepath.Dir(self), v.path)
		if sourceNotFoundExcused(r, s.mentions, v.path, shown) {
			continue
		}
		in.Add("source-not-found", src.call.Pos(), 1, fmt.Sprintf("%s is sourced from the script's directory but does not exist: the script fails at this line; fix the path", shown))
	}
}

// sourceNotFoundSource is a source or . command and the word of the file
// it reads.
type sourceNotFoundSource struct {
	call    *syntax.CallExpr
	word    *syntax.Word
	scope   *syntax.FuncDecl // nil at the top level
	checked bool             // its status is tested, or its errors silenced
}

// sourceNotFoundMention is a word of the file other than a sourced path:
// an argument, a redirection, the operand of a test.
type sourceNotFoundMention struct {
	word   *syntax.Word
	scope  *syntax.FuncDecl
	test   bool // the operand of a file test: [[ -f … ]], [ -r … ]
	writes bool // a file written: > env.sh, cp a "$out/env.sh", curl -o …
}

// sourceNotFoundWriters are the commands that create the files they are
// given.
var sourceNotFoundWriters = map[string]bool{
	"cp": true, "mv": true, "ln": true, "install": true, "touch": true, "tee": true,
	"curl": true, "wget": true, "rsync": true, "scp": true,
}

// sourceNotFoundAssign is an assignment of a value to a variable.
type sourceNotFoundAssign struct {
	value  *syntax.Word
	end    int              // the offset where the assignment ends
	scope  *syntax.FuncDecl // nil at the top level
	direct bool             // a statement of the file or of a function's body, run every time
}

// sourceNotFoundVar is how a file sets a variable.
type sourceNotFoundVar struct {
	values []sourceNotFoundAssign
	decls  []*syntax.FuncDecl // the scopes of its declarations without a value: local x
	other  bool               // set another way: read, for, unset, +=, x[i]=, ${x:=…}
}

type sourceNotFoundScanned struct {
	sources  []sourceNotFoundSource
	mentions []sourceNotFoundMention
	vars     map[string]*sourceNotFoundVar
}

// sourceNotFoundScan collects the source commands of a file, the other
// words that may name a file, and the assignments of its variables.
func sourceNotFoundScan(tree *syntax.File) *sourceNotFoundScanned {
	s := &sourceNotFoundScanned{vars: map[string]*sourceNotFoundVar{}}
	variable := func(name string) *sourceNotFoundVar {
		v := s.vars[name]
		if v == nil {
			v = &sourceNotFoundVar{}
			s.vars[name] = v
		}
		return v
	}
	other := func(name string) { variable(name).other = true }
	var stack []syntax.Node
	syntax.Walk(tree, func(n syntax.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		scope := sourceNotFoundScope(stack)
		switch c := n.(type) {
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				direct := sourceNotFoundDirect(stack)
				for _, a := range c.Assigns {
					sourceNotFoundAssigned(variable(a.Name.Value), a, scope, direct)
				}
				break
			}
			for _, a := range c.Assigns {
				other(a.Name.Value) // X=1 cmd: for one command
			}
			name, args := sourceNotFoundCommand(c)
			if name == "source" || name == "." {
				if len(args) > 0 && args[0].Lit() == "--" {
					args = args[1:]
				}
				if len(args) > 0 {
					s.sources = append(s.sources, sourceNotFoundSource{call: c, word: args[0], scope: scope, checked: sourceNotFoundChecked(stack)})
				}
				break
			}
			for _, w := range c.Args[1:] {
				s.mentions = append(s.mentions, sourceNotFoundMention{word: w, scope: scope, writes: sourceNotFoundWriters[name]})
			}
			for i, w := range args {
				if v, _ := check.Static(w); (name == "[" || name == "test") && check.LogicFileTests[v] && i+1 < len(args) {
					s.mentions = append(s.mentions, sourceNotFoundMention{word: args[i+1], scope: scope, test: true})
				}
			}
			names := check.AssignedBy(name, args)
			if name == "unset" {
				names = args
			}
			for _, w := range names {
				if v, ok := check.Static(w); ok {
					other(v)
				}
			}
		case *syntax.DeclClause:
			sourceNotFoundDecl(c, scope, sourceNotFoundDirect(stack), variable)
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				other(it.Name.Value)
			}
		case *syntax.BinaryArithm:
			if w, ok := c.X.(*syntax.Word); ok && check.IsArithmAssign(c.Op) {
				other(w.Lit())
			}
		case *syntax.UnaryArithm:
			if w, ok := c.X.(*syntax.Word); ok && (c.Op == syntax.Inc || c.Op == syntax.Dec) {
				other(w.Lit())
			}
		case *syntax.ParamExp:
			if c.Param != nil && c.Exp != nil && (c.Exp.Op == syntax.AssignUnset || c.Exp.Op == syntax.AssignUnsetOrNull) {
				other(c.Param.Value)
			}
		case *syntax.Redirect:
			switch c.Op {
			case syntax.RdrOut, syntax.AppOut, syntax.RdrClob, syntax.RdrAll, syntax.AppAll, syntax.RdrInOut:
				s.mentions = append(s.mentions, sourceNotFoundMention{word: c.Word, scope: scope, writes: true})
			}
		case *syntax.UnaryTest:
			if w, ok := c.X.(*syntax.Word); ok && check.LogicFileTests[c.Op.String()] {
				s.mentions = append(s.mentions, sourceNotFoundMention{word: w, scope: scope, test: true})
			}
		}
		stack = append(stack, n)
		return true
	})
	return s
}

// sourceNotFoundAssigned notes an assignment: x=…, local x=…, x+=….
func sourceNotFoundAssigned(v *sourceNotFoundVar, a *syntax.Assign, scope *syntax.FuncDecl, direct bool) {
	if a.Append || a.Index != nil || a.Array != nil || a.Value == nil {
		v.other = true
		return
	}
	v.values = append(v.values, sourceNotFoundAssign{value: a.Value, end: int(a.End().Offset()), scope: scope, direct: direct})
}

// sourceNotFoundDecl notes the variables of a declare, local, export or
// readonly. An option other than -r, -x or -g (-i, -a, -n, -l…) changes
// what the value becomes: its variables are not followed.
func sourceNotFoundDecl(c *syntax.DeclClause, scope *syntax.FuncDecl, direct bool, variable func(string) *sourceNotFoundVar) {
	plain := c.Variant.Value != "nameref"
	for _, a := range c.Args {
		if a.Name == nil {
			if v, ok := check.Static(a.Value); !ok || strings.TrimLeft(v, "-+rxg") != "" {
				plain = false
			}
		}
	}
	for _, a := range c.Args {
		if a.Name == nil {
			continue
		}
		v := variable(a.Name.Value)
		switch {
		case !plain:
			v.other = true
		case a.Naked:
			// export x and readonly x keep the value; local x makes a new
			// variable, empty.
			if c.Variant.Value != "export" && c.Variant.Value != "readonly" {
				v.decls = append(v.decls, scope)
			}
		default:
			sourceNotFoundAssigned(v, a, scope, direct)
		}
	}
}

// sourceNotFoundScope returns the function a node is in, the innermost
// one, or nil at the top level.
func sourceNotFoundScope(stack []syntax.Node) *syntax.FuncDecl {
	for i := len(stack) - 1; i >= 0; i-- {
		if fn, ok := stack[i].(*syntax.FuncDecl); ok {
			return fn
		}
	}
	return nil
}

// sourceNotFoundDirect reports whether the statement on top of the stack
// runs every time its scope runs: a statement of the file, or of the body
// of a function, not in a branch, a loop, a list or a subshell.
func sourceNotFoundDirect(stack []syntax.Node) bool {
	n := len(stack)
	if n < 2 {
		return false
	}
	s, ok := stack[n-1].(*syntax.Stmt)
	if !ok || s.Background || s.Coprocess {
		return false
	}
	switch stack[n-2].(type) {
	case *syntax.File:
		return true
	case *syntax.Block:
		if n < 4 {
			return false
		}
		_, body := stack[n-3].(*syntax.Stmt)
		_, fn := stack[n-4].(*syntax.FuncDecl)
		return body && fn
	}
	return false
}

// sourceNotFoundChecked reports whether the source command on top of the
// stack has its failure handled: its errors silenced (2>/dev/null), its
// status tested (if source …, source … && …, ! source …), or a fallback
// other than exit or return (source … || true).
func sourceNotFoundChecked(stack []syntax.Node) bool {
	s, ok := stack[len(stack)-1].(*syntax.Stmt)
	if !ok || s.Negated {
		return true
	}
	for _, r := range s.Redirs {
		if r.Op == syntax.RdrAll || r.Op == syntax.AppAll || (r.N != nil && r.N.Value == "2") {
			return true
		}
	}
	for i := len(stack) - 2; i >= 0; i-- {
		child := stack[i+1]
		switch p := stack[i].(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.BinaryCmd:
			if p.X != child {
				continue
			}
			if p.Op != syntax.OrStmt || !sourceNotFoundStops(p.Y) {
				return true
			}
		case *syntax.IfClause:
			if s, ok := child.(*syntax.Stmt); ok && slices.Contains(p.Cond, s) {
				return true
			}
		case *syntax.WhileClause:
			if s, ok := child.(*syntax.Stmt); ok && slices.Contains(p.Cond, s) {
				return true
			}
		case *syntax.Stmt:
			if p.Negated {
				return true
			}
		}
	}
	return false
}

// sourceNotFoundStops reports whether a statement ends the script or the
// function: exit, return, or a block that ends with one.
func sourceNotFoundStops(s *syntax.Stmt) bool {
	switch c := s.Cmd.(type) {
	case *syntax.CallExpr:
		name, _ := sourceNotFoundCommand(c)
		return name == "exit" || name == "return"
	case *syntax.Block:
		return len(c.Stmts) > 0 && sourceNotFoundStops(c.Stmts[len(c.Stmts)-1])
	}
	return false
}

// sourceNotFoundCommand returns the name of the command a call runs, past
// the wrappers and builtin, and its arguments. A leading backslash, which
// skips aliases (\. "$DIR/nvm.sh"), is dropped.
func sourceNotFoundCommand(c *syntax.CallExpr) (string, []*syntax.Word) {
	name, args := check.Command(c)
	if name == "builtin" && len(args) > 0 {
		next, ok := check.Static(args[0])
		if !ok {
			return "", nil
		}
		name, args = next, args[1:]
	}
	return strings.TrimPrefix(name, `\`), args
}

// sourceNotFoundValue is the value of a word that names a path from the
// script's own directory, made absolute: the analysed file stands for
// ${BASH_SOURCE[0]}.
type sourceNotFoundValue struct {
	path string
	// named: the value ends with a name of its own (a.sh, /lib), which
	// dirname strips whatever the form of the path the script was called
	// with. ${BASH_SOURCE%/*} ends with none: it is ., scripts or /abs/scripts.
	named bool
	// canonical: an absolute path without . or .., from pwd or realpath,
	// whose dirname is its parent.
	canonical bool
}

type sourceNotFoundResolver struct {
	self      string // the absolute path of the analysed file
	dollar0   bool   // $0 is the file: it has a shebang, it is run rather than sourced
	library   bool   // no shebang: its functions run when the caller wants, with the caller's globals
	vars      map[string]*sourceNotFoundVar
	clobbered map[string]bool // the variables a sourced file sets
	visiting  map[string]bool
}

// sourceNotFoundAssignment finds the names a file assigns, roughly: x=,
// local x=, x+=, ${x:=…}.
var sourceNotFoundAssignment = regexp.MustCompile(`(?:^|[^\w$])([A-Za-z_]\w*)(?:\+|:)?=`)

// word returns the value of a word that starts with an anchor to the
// script's directory and goes on with literal text only: "$DIR/lib/x.sh",
// "$(dirname "$0")"/x.sh. at and scope say where the word is used.
func (r *sourceNotFoundResolver) word(w *syntax.Word, at int, scope *syntax.FuncDecl) (sourceNotFoundValue, bool) {
	var parts []syntax.WordPart
	quoted := map[syntax.WordPart]bool{}
	for _, p := range w.Parts {
		dq, ok := p.(*syntax.DblQuoted)
		if !ok {
			parts = append(parts, p)
			continue
		}
		if dq.Dollar {
			return sourceNotFoundValue{}, false
		}
		for _, q := range dq.Parts {
			parts = append(parts, q)
			quoted[q] = true
		}
	}
	if len(parts) == 0 {
		return sourceNotFoundValue{}, false
	}
	v, ok := r.expansion(parts[0], at, scope)
	if !ok {
		return sourceNotFoundValue{}, false
	}
	var b strings.Builder
	for _, p := range parts[1:] {
		lit, ok := sourceNotFoundLiteral(p, quoted[p])
		if !ok {
			return sourceNotFoundValue{}, false
		}
		b.WriteString(lit)
	}
	suffix := b.String()
	if suffix == "" {
		return v, true
	}
	if !v.named && !v.canonical && !strings.HasPrefix(suffix, "/") {
		return sourceNotFoundValue{}, false
	}
	return sourceNotFoundValue{path: v.path + suffix, named: v.named || strings.Trim(suffix, "/") != ""}, true
}

// sourceNotFoundLiteral returns the text of a literal part of a word, with
// no glob, brace or escape that the shell would change.
func sourceNotFoundLiteral(p syntax.WordPart, quoted bool) (string, bool) {
	switch p := p.(type) {
	case *syntax.Lit:
		if strings.Contains(p.Value, `\`) || (!quoted && strings.ContainsAny(p.Value, "*?[{")) {
			return "", false
		}
		return p.Value, true
	case *syntax.SglQuoted:
		return p.Value, !p.Dollar
	}
	return "", false
}

func (r *sourceNotFoundResolver) expansion(p syntax.WordPart, at int, scope *syntax.FuncDecl) (sourceNotFoundValue, bool) {
	switch p := p.(type) {
	case *syntax.ParamExp:
		return r.param(p, at, scope)
	case *syntax.CmdSubst:
		return r.subst(p, at, scope)
	}
	return sourceNotFoundValue{}, false
}

// param resolves ${BASH_SOURCE[0]}, $0 in a script with a shebang, a
// variable set once, and ${…%/*} of one of these.
func (r *sourceNotFoundResolver) param(p *syntax.ParamExp, at int, scope *syntax.FuncDecl) (sourceNotFoundValue, bool) {
	fail := sourceNotFoundValue{}
	if p.Param == nil || p.Excl || p.Length || p.Width || p.IsSet || p.Flags != nil || p.NestedParam != nil ||
		len(p.Modifiers) > 0 || p.Slice != nil || p.Repl != nil || p.Names != 0 {
		return fail, false
	}
	name := p.Param.Value
	var v sourceNotFoundValue
	switch {
	case name == "BASH_SOURCE":
		if p.Index != nil {
			if w, ok := p.Index.(*syntax.Word); !ok || w.Lit() != "0" {
				return fail, false
			}
		}
		v = sourceNotFoundValue{path: r.self, named: true}
	case p.Index != nil:
		return fail, false
	case name == "0":
		if !r.dollar0 {
			return fail, false
		}
		v = sourceNotFoundValue{path: r.self, named: true}
	case check.Identifier.MatchString(name):
		var ok bool
		if v, ok = r.variable(name, at, scope); !ok {
			return fail, false
		}
	default:
		return fail, false
	}
	if p.Exp == nil {
		return v, true
	}
	switch p.Exp.Op {
	case syntax.ErrorUnset, syntax.ErrorUnsetOrNull, syntax.DefaultUnset, syntax.DefaultUnsetOrNull:
		return v, true // set, and not empty: the value itself
	case syntax.RemSmallSuffix:
		pattern, ok := check.Static(p.Exp.Word)
		if !ok || pattern != "/*" || (!v.named && !v.canonical) {
			return fail, false
		}
		i := strings.LastIndex(v.path, "/")
		if i <= 0 || i == len(v.path)-1 {
			return fail, false
		}
		return sourceNotFoundValue{path: v.path[:i], canonical: v.canonical}, true
	}
	return fail, false
}

// variable resolves a variable assigned once in the file, by a statement
// of its own: at the top level, used after it, or in a function of a
// script; in a function, used after it in the same function. In a library
// (no shebang), a function runs when its caller calls it, after the caller
// may have set a global of the same name: a variable of its top level is
// followed at the top level only.
func (r *sourceNotFoundResolver) variable(name string, at int, scope *syntax.FuncDecl) (sourceNotFoundValue, bool) {
	fail := sourceNotFoundValue{}
	v := r.vars[name]
	if v == nil || v.other || len(v.values) != 1 || r.visiting[name] || r.clobbered[name] {
		return fail, false
	}
	a := v.values[0]
	if !a.direct || (r.library && a.scope == nil && scope != nil) {
		return fail, false
	}
	for _, d := range v.decls {
		if d != a.scope {
			return fail, false
		}
	}
	if (a.scope != nil && scope != a.scope) || (scope == a.scope && at < a.end) {
		return fail, false
	}
	r.visiting[name] = true
	defer delete(r.visiting, name)
	return r.word(a.value, a.end, a.scope)
}

// subst resolves $(dirname …), $(realpath …), $(readlink -f …) and
// $(cd … && pwd).
func (r *sourceNotFoundResolver) subst(cs *syntax.CmdSubst, at int, scope *syntax.FuncDecl) (sourceNotFoundValue, bool) {
	fail := sourceNotFoundValue{}
	for _, s := range cs.Stmts {
		if s.Negated || s.Background || s.Coprocess {
			return fail, false
		}
	}
	switch len(cs.Stmts) {
	case 1:
		switch c := cs.Stmts[0].Cmd.(type) {
		case *syntax.CallExpr:
			return r.pathCommand(c, at, scope)
		case *syntax.BinaryCmd:
			if c.Op == syntax.AndStmt {
				return r.cdPwd(c.X, c.Y, at, scope)
			}
		}
	case 2:
		return r.cdPwd(cs.Stmts[0], cs.Stmts[1], at, scope)
	}
	return fail, false
}

// pathCommand resolves dirname, realpath and readlink -f of a path.
func (r *sourceNotFoundResolver) pathCommand(c *syntax.CallExpr, at int, scope *syntax.FuncDecl) (sourceNotFoundValue, bool) {
	fail := sourceNotFoundValue{}
	name, args := sourceNotFoundCommand(c)
	var operand *syntax.Word
	var ok bool
	switch name {
	case "dirname":
		operand, ok = sourceNotFoundOperand(args, func(string) bool { return false })
	case "realpath":
		operand, ok = sourceNotFoundOperand(args, func(o string) bool {
			return slices.Contains([]string{"-e", "-m", "-q", "-P", "--canonicalize-existing", "--canonicalize-missing", "--quiet", "--physical"}, o)
		})
	case "readlink":
		canonical := false
		operand, ok = sourceNotFoundOperand(args, func(o string) bool {
			if strings.HasPrefix(o, "--canonicalize") {
				canonical = true
				return true
			}
			canonical = canonical || strings.ContainsAny(o, "fem")
			return strings.TrimLeft(o[1:], "femnqsvz") == ""
		})
		ok = ok && canonical
	}
	if !ok {
		return fail, false
	}
	v, ok := r.word(operand, at, scope)
	if !ok {
		return fail, false
	}
	if name == "dirname" {
		if !v.named && !v.canonical {
			return fail, false
		}
		return sourceNotFoundValue{path: sourceNotFoundDirname(v.path), canonical: v.canonical}, true
	}
	real, err := filepath.EvalSymlinks(v.path)
	if err != nil {
		return fail, false
	}
	return sourceNotFoundValue{path: real, canonical: true}, true
}

// cdPwd resolves cd DIR && pwd, cd DIR || exit; pwd: the absolute path of
// DIR.
func (r *sourceNotFoundResolver) cdPwd(cdStmt, pwdStmt *syntax.Stmt, at int, scope *syntax.FuncDecl) (sourceNotFoundValue, bool) {
	fail := sourceNotFoundValue{}
	if or, ok := cdStmt.Cmd.(*syntax.BinaryCmd); ok && or.Op == syntax.OrStmt {
		cdStmt = or.X
	}
	cd, ok := cdStmt.Cmd.(*syntax.CallExpr)
	if !ok || cdStmt.Negated {
		return fail, false
	}
	pwd, ok := pwdStmt.Cmd.(*syntax.CallExpr)
	if !ok {
		return fail, false
	}
	name, args := sourceNotFoundCommand(pwd)
	if name != "pwd" {
		return fail, false
	}
	physical := false
	for _, a := range args {
		switch v, _ := check.Static(a); v {
		case "-P":
			physical = true
		case "-L":
		default:
			return fail, false
		}
	}
	if name, args = sourceNotFoundCommand(cd); name != "cd" {
		return fail, false
	}
	operand, ok := sourceNotFoundOperand(args, func(o string) bool {
		physical = physical || o == "-P"
		return o == "-P" || o == "-L" || o == "-e"
	})
	if !ok {
		return fail, false
	}
	v, ok := r.word(operand, at, scope)
	if !ok {
		return fail, false
	}
	if info, err := os.Stat(v.path); err != nil || !info.IsDir() {
		return fail, false
	}
	if !physical {
		return sourceNotFoundValue{path: filepath.Clean(v.path), canonical: true}, true
	}
	real, err := filepath.EvalSymlinks(v.path)
	if err != nil {
		return fail, false
	}
	return sourceNotFoundValue{path: real, canonical: true}, true
}

// sourceNotFoundOperand returns the one operand of a command, past its
// options (each accepted by option) and an optional --.
func sourceNotFoundOperand(args []*syntax.Word, option func(string) bool) (*syntax.Word, bool) {
	var operands []*syntax.Word
	options := true
	for _, a := range args {
		v, ok := check.Static(a)
		switch {
		case options && ok && v == "--":
			options = false
		case options && ok && len(v) > 1 && strings.HasPrefix(v, "-"):
			if !option(v) {
				return nil, false
			}
		default:
			operands = append(operands, a)
		}
	}
	if len(operands) != 1 {
		return nil, false
	}
	return operands[0], true
}

// sourceNotFoundDirname strips the last name of a path, as dirname does:
// lexically, .. included.
func sourceNotFoundDirname(p string) string {
	p = strings.TrimRight(p, "/")
	i := strings.LastIndex(p, "/")
	if i <= 0 {
		return "/"
	}
	return strings.TrimRight(p[:i], "/")
}

// sourceNotFoundMissing reports whether a stat failed because the path, or
// one of its directories, does not exist.
func sourceNotFoundMissing(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// sourceNotFoundShown is the path as the script names it from its
// directory: lib/log.sh, ../lib/log.sh.
func sourceNotFoundShown(dir, target string) string {
	if rest, ok := strings.CutPrefix(target, dir+string(filepath.Separator)); ok {
		return rest
	}
	if rel, err := filepath.Rel(dir, filepath.Clean(target)); err == nil {
		return rel
	}
	return target
}

// sourceNotFoundTemplates are the markers of a template the user copies
// to the file: config.sh.example, config.example.sh, env.sh.in.
var sourceNotFoundTemplates = []string{"example", "sample", "dist", "template", "tmpl", "tpl", "default", "in"}

// sourceNotFoundExcused reports whether a missing file is not to be
// reported: it is not meant to be in the repository, or the script knows
// it may be missing.
func sourceNotFoundExcused(r *sourceNotFoundResolver, mentions []sourceNotFoundMention, target, shown string) bool {
	clean := filepath.Clean(target)
	base := filepath.Base(clean)
	// .env, .venv/bin/activate, venv/bin/activate, node_modules/…
	for _, name := range strings.Split(filepath.ToSlash(shown), "/") {
		if (strings.HasPrefix(name, ".") && name != "." && name != "..") || name == "node_modules" {
			return true
		}
	}
	if base == "activate" {
		return true
	}
	// Named elsewhere in the script, tested or written: [[ -f $f ]],
	// curl -o "$DIR/lib.sh", ./configure > env.sh.
	for _, m := range mentions {
		if m.test || m.writes {
			if tail := sourceNotFoundTail(m.word); tail == base || strings.HasSuffix(tail, "/"+base) {
				return true
			}
		}
		v, ok := r.word(m.word, int(m.word.Pos().Offset()), m.scope)
		if !ok {
			continue
		}
		mentioned := filepath.Clean(v.path)
		if mentioned == clean || (m.test && strings.HasPrefix(clean, mentioned+string(filepath.Separator))) {
			return true
		}
	}
	dir := filepath.Dir(clean)
	stem, ext := strings.TrimSuffix(base, filepath.Ext(base)), filepath.Ext(base)
	for _, t := range sourceNotFoundTemplates {
		for _, sibling := range []string{base + "." + t, stem + "." + t + ext, stem + "-" + t + ext, stem + "_" + t + ext} {
			if _, err := os.Stat(filepath.Join(dir, sibling)); err == nil {
				return true
			}
		}
	}
	if sourceNotFoundEmptyParent(dir) {
		return true // a submodule not checked out
	}
	root := sourceNotFoundRoot(filepath.Dir(r.self))
	if root == "" {
		return false
	}
	if !strings.HasPrefix(clean, root+string(filepath.Separator)) {
		return true // in another repository
	}
	return sourceNotFoundIgnored(root, clean)
}

// sourceNotFoundTail returns the literal text a word ends with: /lib.sh
// for "$OUT/lib.sh".
func sourceNotFoundTail(w *syntax.Word) string {
	var parts []syntax.WordPart
	for _, p := range w.Parts {
		if dq, ok := p.(*syntax.DblQuoted); ok {
			parts = append(parts, dq.Parts...)
			continue
		}
		parts = append(parts, p)
	}
	tail := ""
	for i := len(parts) - 1; i >= 0; i-- {
		lit, ok := sourceNotFoundLiteral(parts[i], true)
		if !ok {
			break
		}
		tail = lit + tail
	}
	return tail
}

// sourceNotFoundEmptyParent reports whether the deepest directory of a
// path that exists is empty.
func sourceNotFoundEmptyParent(dir string) bool {
	for {
		entries, err := os.ReadDir(dir)
		if err == nil {
			return len(entries) == 0
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false
		}
		dir = parent
	}
}

// sourceNotFoundRoot returns the root of the git repository a directory is
// in, or "".
func sourceNotFoundRoot(dir string) string {
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// sourceNotFoundIgnored reports whether a .gitignore of the repository,
// between the file and the root, matches the file: a file generated or
// written by each user, never committed. Negations (!x) are not read: the
// file is given the benefit of the doubt.
func sourceNotFoundIgnored(root, file string) bool {
	for dir := filepath.Dir(file); ; dir = filepath.Dir(dir) {
		if sourceNotFoundIgnoredBy(filepath.Join(dir, ".gitignore"), dir, file) {
			return true
		}
		if dir == root || filepath.Dir(dir) == dir {
			return false
		}
	}
}

func sourceNotFoundIgnoredBy(gitignore, dir, file string) bool {
	f, err := os.Open(gitignore)
	if err != nil {
		return false
	}
	defer f.Close()
	rel, err := filepath.Rel(dir, file)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		if discover.Glob(strings.TrimPrefix(line, "/")).MatchString(rel) {
			return true
		}
	}
	return false
}
