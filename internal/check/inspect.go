package check

import (
	"path"
	"regexp"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/metrics"
)

// inspect reads on the syntax tree and the comments of a script what the
// rules need beyond the measures of package metrics. It returns candidate
// findings, before the settings: Findings drops those of the rules that are
// off, and for a rule with a max, those at or under it, then adds the max to
// the message.
func inspect(file *metrics.File, src []byte, tree *syntax.File) []Finding {
	in := &inspector{file: file, src: src, tree: tree}
	in.scopes()
	in.conditions()
	in.strictMode()
	in.dynamicCode()
	in.remoteCode()
	in.hardcodedTmp()
	in.hardcodedSecrets()
	in.comments()
	return in.found
}

type inspector struct {
	file  *metrics.File
	src   []byte
	tree  *syntax.File
	found []Finding
}

// add records a candidate at pos, in the function that holds it.
func (in *inspector) add(rule string, pos syntax.Pos, value int, msg string) {
	line := int(pos.Line())
	in.found = append(in.found, Finding{
		Rule: rule, Location: Location{Path: in.file.Path, Line: line, Col: int(pos.Col())},
		Function: in.file.FunctionAt(line).Name, Value: value, Message: msg,
	})
}

// funcDecls returns every function declaration of the tree, nested ones
// included, in source order.
func funcDecls(tree *syntax.File) []*syntax.FuncDecl {
	var out []*syntax.FuncDecl
	syntax.Walk(tree, func(n syntax.Node) bool {
		if fn, ok := n.(*syntax.FuncDecl); ok {
			out = append(out, fn)
		}
		return true
	})
	return out
}

// walkBody walks the body of a function without entering the functions it
// declares, nor, when skipSubshells, the code that runs in a subshell:
// ( … ), $( … ), <( … ).
func walkBody(fn *syntax.FuncDecl, skipSubshells bool, visit func(syntax.Node) bool) {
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

// static returns the value of a word made of literals and quotes only,
// with no expansion: what the shell passes no matter the environment.
func static(w *syntax.Word) (string, bool) {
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

// prefix returns the literal text a word starts with, up to its first
// expansion.
func prefix(w *syntax.Word) string {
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

// wrappers run the command that follows them: sudo bash, env sh.
var wrappers = map[string]bool{"sudo": true, "doas": true, "env": true, "command": true, "exec": true, "nohup": true, "time": true, "nice": true}

// sudoValueOptions are the sudo options followed by a value: sudo -u bob bash.
var sudoValueOptions = map[string]bool{"-u": true, "-g": true, "-C": true, "-D": true, "-h": true, "-p": true, "-r": true, "-t": true, "-U": true}

// command returns the name of the command a call runs, past the wrappers
// (sudo -E bash -s: bash), and its arguments. The name is the base of a
// path: /bin/bash is bash. It is "" when the command is not a literal.
func command(c *syntax.CallExpr) (string, []*syntax.Word) {
	args := c.Args
	for len(args) > 0 {
		name, ok := static(args[0])
		if !ok {
			return "", nil
		}
		name = path.Base(name)
		if !wrappers[name] {
			return name, args[1:]
		}
		args = args[1:]
		// Skip the wrapper's options and env's assignments.
		for len(args) > 0 {
			arg, ok := static(args[0])
			if !ok || !(strings.HasPrefix(arg, "-") || (name == "env" && strings.Contains(arg, "="))) {
				break
			}
			args = args[1:]
			if (name == "sudo" || name == "doas") && sudoValueOptions[arg] && len(args) > 0 {
				args = args[1:]
			}
		}
	}
	return "", nil
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// lines returns the lines of src, without their line feed.
func lines(src []byte) []string {
	text := strings.TrimSuffix(string(src), "\n")
	return strings.Split(text, "\n")
}
