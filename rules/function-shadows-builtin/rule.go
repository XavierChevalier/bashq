package functionshadowsbuiltin

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "function-shadows-builtin",
		Summary:        "a function is named like a builtin or a keyword: test, cd, echo",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(functionShadowsBuiltin)
}

// functionShadowsBuiltinBuiltins are the builtins of bash 5.2 (compgen -b)
// that a function replaces, each mapped to whether a POSIX shell (dash)
// has it too. The builtins of an interactive shell are left out: a script
// never calls help, history, fc, bind, bg, fg, logout or suspend, and help
// is the usual name of a script's usage function.
var functionShadowsBuiltinBuiltins = map[string]bool{
	".": true, ":": true, "[": true, "alias": true, "break": true, "builtin": false,
	"caller": false, "cd": true, "command": true, "compgen": false, "complete": false,
	"compopt": false, "continue": true, "declare": false, "dirs": false, "disown": false,
	"echo": true, "enable": false, "eval": true, "exec": true, "exit": true, "export": true,
	"false": true, "getopts": true, "hash": true, "jobs": true, "kill": true, "let": false,
	"local": true, "mapfile": false, "popd": false, "printf": true, "pushd": false,
	"pwd": true, "read": true, "readarray": false, "readonly": true, "return": true,
	"set": true, "shift": true, "shopt": false, "source": false, "test": true, "times": true,
	"trap": true, "true": true, "type": true, "typeset": false, "ulimit": true, "umask": true,
	"unalias": true, "unset": true, "wait": true,
}

// functionShadowsBuiltinKeywords are the reserved words of bash 5.2
// (compgen -k). Only function if { … } defines one, never if() { … }, and
// the keyword always wins: a call to the function runs the keyword.
var functionShadowsBuiltinKeywords = map[string]bool{
	"if": true, "then": true, "else": true, "elif": true, "fi": true, "case": true,
	"esac": true, "for": true, "select": true, "while": true, "until": true, "do": true,
	"done": true, "in": true, "function": true, "time": true, "{": true, "}": true,
	"!": true, "[[": true, "]]": true, "coproc": true,
}

// functionShadowsBuiltin reports the functions named like a builtin, which
// they replace for the whole script and the libraries it sources, or like a
// keyword, which they can never replace. Not reported: a wrapper that calls
// the builtin (builtin cd, command cd), a definition in a subshell or in a
// test case (test_*, before_each, after_each: bashx runs each in a
// subshell), and a polyfill made under a condition that names it or the
// bash version. In a script for another shell (#!/bin/sh), only the
// builtins that shell has count.
func functionShadowsBuiltin(in *check.Inspector) {
	if !in.On("function-shadows-builtin") {
		return
	}
	posix := false
	if len(in.Lines) > 0 {
		shell, _ := check.ConventionsShebang(strings.TrimSuffix(in.Lines[0], "\r"))
		posix = shell != "" && shell != "bash"
	}
	polyfills := functionShadowsBuiltinPolyfills(in.Tree)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch x := n.(type) {
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst, *syntax.CoprocClause:
			return false
		case *syntax.Stmt:
			return !x.Background && !x.Coprocess
		case *syntax.BinaryCmd:
			return x.Op != syntax.Pipe && x.Op != syntax.PipeAll
		case *syntax.FuncDecl:
			if x.Name == nil {
				return false
			}
			name := x.Name.Value
			if !polyfills[x] {
				if msg := functionShadowsBuiltinMessage(x, name, posix); msg != "" {
					functionShadowsBuiltinAdd(in, x, msg)
				}
			}
			return !functionShadowsBuiltinCase(name)
		}
		return true
	})
}

// functionShadowsBuiltinMessage returns the message of a function named
// like a builtin or a keyword, or "" when its name is neither, or when it
// wraps the builtin.
func functionShadowsBuiltinMessage(fn *syntax.FuncDecl, name string, posix bool) string {
	fix := "rename it"
	if check.Identifier.MatchString(name) {
		fix += ", e.g. app::" + name
	}
	if functionShadowsBuiltinKeywords[name] {
		return fmt.Sprintf("function %s is named like the keyword %s: a call to %s runs the keyword, never the function; %s", name, name, name, fix)
	}
	inPosix, ok := functionShadowsBuiltinBuiltins[name]
	if !ok || (posix && !inPosix) || functionShadowsBuiltinWrapper(fn, name) {
		return ""
	}
	return fmt.Sprintf("function %s replaces the builtin %s for the whole script and the libraries it sources: every %s call runs the function; %s", name, name, name, fix)
}

// functionShadowsBuiltinAdd reports a function, on its whole range.
func functionShadowsBuiltinAdd(in *check.Inspector, fn *syntax.FuncDecl, msg string) {
	line := int(fn.Pos().Line())
	for _, f := range in.File.Functions {
		if f.Line == line && f.Name == fn.Name.Value {
			in.AddFunc("function-shadows-builtin", f, 1, msg)
			return
		}
	}
	in.Add("function-shadows-builtin", fn.Name.Pos(), 1, msg)
}

// functionShadowsBuiltinWrapper reports whether a function calls the
// builtin it is named after, on purpose: builtin cd, command cd,
// command -p cd. A name that cannot be read (builtin "$FUNCNAME") counts.
func functionShadowsBuiltinWrapper(fn *syntax.FuncDecl, name string) bool {
	found := false
	check.WalkBody(fn, false, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if found || !ok || len(c.Args) < 2 {
			return !found
		}
		first, _ := check.Static(c.Args[0])
		first = strings.TrimPrefix(first, `\`)
		if first != "builtin" && first != "command" {
			return true
		}
		args := c.Args[1:]
		for len(args) > 1 {
			if opt, _ := check.Static(args[0]); opt != "--" && (first != "command" || opt != "-p") {
				break
			}
			args = args[1:]
		}
		called, ok := check.Static(args[0])
		found = !ok || called == name
		return !found
	})
	return found
}

// functionShadowsBuiltinCase reports whether a function is a test case or
// one of its hooks, which bashx runs in a subshell of its own: what it
// defines ends with the case.
func functionShadowsBuiltinCase(name string) bool {
	return strings.HasPrefix(name, "test_") || name == "before_each" || name == "after_each"
}

// functionShadowsBuiltinPolyfills returns the definitions made under a
// condition that names them or reads the bash version:
// command -v mapfile >/dev/null || mapfile() { … }, or
// if (( BASH_VERSINFO[0] < 4 )); then readarray() { … }; fi. They stand in
// for a builtin that an older bash, or another shell, does not have.
func functionShadowsBuiltinPolyfills(tree *syntax.File) map[*syntax.FuncDecl]bool {
	out := map[*syntax.FuncDecl]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		var conds []syntax.Node
		switch x := n.(type) {
		case *syntax.IfClause:
			for _, s := range x.Cond {
				conds = append(conds, s)
			}
		case *syntax.BinaryCmd:
			if x.Op == syntax.AndStmt || x.Op == syntax.OrStmt {
				conds = append(conds, x.X)
			}
		case *syntax.CaseClause:
			conds = append(conds, x.Word)
		}
		if len(conds) == 0 {
			return true
		}
		named := map[string]bool{}
		for _, c := range conds {
			syntax.Walk(c, func(m syntax.Node) bool {
				if lit, ok := m.(*syntax.Lit); ok {
					named[lit.Value] = true
				}
				return true
			})
		}
		version := named["BASH_VERSINFO"] || named["BASH_VERSION"]
		syntax.Walk(n, func(m syntax.Node) bool {
			if fn, ok := m.(*syntax.FuncDecl); ok && fn.Name != nil && (version || named[fn.Name.Value]) {
				out[fn] = true
			}
			return true
		})
		return true
	})
	return out
}
