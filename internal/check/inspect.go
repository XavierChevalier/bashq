package check

import (
	"path"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/metrics"
)

// inspect runs the file checks of the rules on a script: its measures
// (package metrics), its syntax tree and its comments. It returns candidate
// findings: Findings drops those of the rules that are off, and for a rule
// with a max, those at or under it, then adds the max to the message. The
// settings are there for the options of a rule (rules.<rule>.options), and
// to skip the work of rules that are off (in.On).
func inspect(file *metrics.File, src []byte, tree *syntax.File, s *Settings) []Finding {
	in := &Inspector{File: file, Src: src, Tree: tree, s: s, Lines: Lines(src)}
	for _, check := range fileChecks {
		check(in)
	}
	return in.found
}

// fileChecks are the checks of one script that the packages rules/<rule>
// register in their init function, one per rule.
var fileChecks []func(*Inspector)

// RegisterFileCheck adds a check that runs on every script. It reads
// in.Tree, in.Src, in.Lines and in.File, and reports with in.Add, in.AddAt,
// in.AddFile, in.AddFunc or in.AddFinding.
func RegisterFileCheck(check func(*Inspector)) { fileChecks = append(fileChecks, check) }

type Inspector struct {
	File  *metrics.File
	Src   []byte
	Tree  *syntax.File
	s     *Settings
	Lines []string // the lines of src, without their line feed
	found []Finding
}

// On reports whether a rule runs: a check skips its work when it does not.
func (in *Inspector) On(rule string) bool { return in.s == nil || in.s.Enabled(rule) }

// AddAt records a candidate at a line and column, in the function that
// holds the line; col 0 is the whole line.
func (in *Inspector) AddAt(rule string, line, col, value int, msg string) {
	in.found = append(in.found, Finding{
		Rule: rule, Location: Location{Path: in.File.Path, Line: line, Col: col},
		Function: in.File.FunctionAt(line).Name, Value: value, Message: msg,
	})
}

// AddFile records a candidate about the whole file: line 1, no function.
func (in *Inspector) AddFile(rule string, value int, msg string) {
	in.found = append(in.found, Finding{
		Rule: rule, Location: Location{Path: in.File.Path, Line: 1}, Value: value, Message: msg,
	})
}

// AddFunc records a candidate about a whole function: its first line, its
// range, its name.
func (in *Inspector) AddFunc(rule string, fn *metrics.Function, value int, msg string) {
	in.found = append(in.found, Finding{
		Rule: rule, Location: Location{Path: in.File.Path, Line: fn.Line, EndLine: fn.EndLine},
		Function: fn.Name, Value: value, Message: msg,
	})
}

// AddFinding records a candidate as it is given, for a location the other
// Add methods do not make: a function other than the one that holds the
// line, a line with no function. Its path is the file's.
func (in *Inspector) AddFinding(f Finding) {
	f.Path = in.File.Path
	in.found = append(in.found, f)
}

// Fix gives the edits that fix the finding added last.
func (in *Inspector) Fix(edits ...Edit) { in.found[len(in.found)-1].Fix = edits }

// Max returns the max of a rule: the configuration's, or its default.
func (in *Inspector) Max(rule string) int {
	if in.s == nil {
		r, _ := Lookup(rule)
		return r.DefaultMax
	}
	return in.s.Max(rule)
}

// Option returns the value of an Option of a rule, or its default.
func (in *Inspector) Option(rule, key string) string {
	if in.s == nil {
		r, _ := Lookup(rule)
		return r.Options[key]
	}
	return in.s.Option(rule, key)
}

// Pattern returns the pattern of a rule: the configuration's, or the
// default.
func (in *Inspector) Pattern(rule string) *regexp.Regexp {
	if in.s != nil {
		if re := in.s.Pattern(rule); re != nil {
			return re
		}
	}
	r, _ := Lookup(rule)
	return regexp.MustCompile(r.DefaultPattern)
}

// Add records a candidate at pos, in the function that holds it.
func (in *Inspector) Add(rule string, pos syntax.Pos, value int, msg string) {
	line := int(pos.Line())
	in.found = append(in.found, Finding{
		Rule: rule, Location: Location{Path: in.File.Path, Line: line, Col: int(pos.Col())},
		Function: in.File.FunctionAt(line).Name, Value: value, Message: msg,
	})
}

// FuncDecls returns every function declaration of the tree, nested ones
// included, in source order.
func FuncDecls(tree *syntax.File) []*syntax.FuncDecl {
	var out []*syntax.FuncDecl
	syntax.Walk(tree, func(n syntax.Node) bool {
		if fn, ok := n.(*syntax.FuncDecl); ok {
			out = append(out, fn)
		}
		return true
	})
	return out
}

// WalkBody walks the body of a function without entering the functions it
// declares, nor, when skipSubshells, the code that runs in a subshell:
// ( … ), $( … ), <( … ).
func WalkBody(fn *syntax.FuncDecl, skipSubshells bool, visit func(syntax.Node) bool) {
	syntax.Walk(fn.Body, func(n syntax.Node) bool {
		switch n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			if skipSubshells {
				return false
			}
		}
		return visit(n)
	})
}

// Static returns the value of a word made of literals and quotes only,
// with no expansion: what the shell passes no matter the environment.
func Static(w *syntax.Word) (string, bool) {
	if w == nil {
		return "", false
	}
	var b strings.Builder
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				lit, ok := inner.(*syntax.Lit)
				if !ok {
					return "", false
				}
				b.WriteString(lit.Value)
			}
		default:
			return "", false
		}
	}
	return b.String(), true
}

// Prefix returns the literal text a word starts with, up to its first
// expansion.
func Prefix(w *syntax.Word) string {
	var b strings.Builder
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				lit, ok := inner.(*syntax.Lit)
				if !ok {
					return b.String()
				}
				b.WriteString(lit.Value)
			}
		default:
			return b.String()
		}
	}
	return b.String()
}

// Wrappers run the command that follows them: sudo bash, env sh.
var Wrappers = map[string]bool{"sudo": true, "doas": true, "env": true, "command": true, "exec": true, "nohup": true, "time": true, "nice": true}

// SudoValueOptions are the sudo options followed by a value: sudo -u bob bash.
var SudoValueOptions = map[string]bool{"-u": true, "-g": true, "-C": true, "-D": true, "-h": true, "-p": true, "-r": true, "-t": true, "-U": true}

// Command returns the name of the Command a call runs, past the wrappers
// (sudo -E bash -s: bash), and its arguments. The name is the base of a
// path: /bin/bash is bash. It is "" when the Command is not a literal.
func Command(c *syntax.CallExpr) (string, []*syntax.Word) {
	args := c.Args
	for len(args) > 0 {
		name, ok := Static(args[0])
		if !ok {
			return "", nil
		}
		name = path.Base(name)
		if !Wrappers[name] {
			return name, args[1:]
		}
		args = args[1:]
		// Skip the wrapper's options and env's assignments.
		for len(args) > 0 {
			arg, ok := Static(args[0])
			if !ok || !(strings.HasPrefix(arg, "-") || (name == "env" && strings.Contains(arg, "="))) {
				break
			}
			args = args[1:]
			if (name == "sudo" || name == "doas") && SudoValueOptions[arg] && len(args) > 0 {
				args = args[1:]
			}
		}
	}
	return "", nil
}

// ReplacedCommands returns the commands a script does not run for real:
// those it defines as functions (curl() { …; } shadows curl), and in a bashx
// test file, those it replaces with a mock (mock curl, test::mock_command
// curl). A rule about how a real command behaves skips them.
func ReplacedCommands(tree *syntax.File) map[string]bool {
	replaced := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.FuncDecl:
			replaced[n.Name.Value] = true
		case *syntax.CallExpr:
			switch name, args := Command(n); name {
			case "mock", "test::mock", "test::mock_command":
				if len(args) > 0 {
					if v, ok := Static(args[0]); ok {
						replaced[v] = true
					}
				}
			}
		}
		return true
	})
	return replaced
}

var Identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Lines returns the Lines of src, without their line feed.
func Lines(src []byte) []string {
	text := strings.TrimSuffix(string(src), "\n")
	return strings.Split(text, "\n")
}
