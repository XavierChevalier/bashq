package check

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// conditions counts the logical operators of every condition: the
// condition of an if, elif, while or until, with the && and || between its
// commands and those inside its tests, and every other [[ … ]] and (( … )).
func (in *Inspector) conditions() {
	counted := map[syntax.Node]bool{}
	var stmtOps func(s *syntax.Stmt) int
	stmtOps = func(s *syntax.Stmt) int {
		switch c := s.Cmd.(type) {
		case *syntax.BinaryCmd:
			if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
				return 1 + stmtOps(c.X) + stmtOps(c.Y)
			}
		case *syntax.TestClause:
			counted[c] = true
			return testOps(c.X)
		case *syntax.ArithmCmd:
			counted[c] = true
			return arithmOps(c.X)
		case *syntax.CallExpr:
			// [ a -a b -o c ]
			if len(c.Args) < 3 {
				return 0
			}
			if name, _ := Static(c.Args[0]); name == "[" || name == "test" {
				n := 0
				for _, w := range c.Args[2:] {
					if v, _ := Static(w); v == "-a" || v == "-o" {
						n++
					}
				}
				return n
			}
		case *syntax.Block:
			n := 0
			for _, s := range c.Stmts {
				n += stmtOps(s)
			}
			return n
		}
		return 0
	}
	report := func(pos syntax.Pos, n int) {
		if n > 0 {
			in.Add("condition-complexity", pos, n, fmt.Sprintf("condition has %d logical operators", n))
		}
	}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		switch c := node.(type) {
		case *syntax.IfClause:
			n := 0
			for _, s := range c.Cond {
				n += stmtOps(s)
			}
			report(c.Position, n)
		case *syntax.WhileClause:
			n := 0
			for _, s := range c.Cond {
				n += stmtOps(s)
			}
			report(c.WhilePos, n)
		case *syntax.TestClause:
			if !counted[c] {
				report(c.Left, testOps(c.X))
			}
		case *syntax.ArithmCmd:
			if !counted[c] {
				report(c.Left, arithmOps(c.X))
			}
		}
		return true
	})
}

// testOps counts the && and || of a [[ … ]] expression.
func testOps(x syntax.TestExpr) int {
	switch t := x.(type) {
	case *syntax.BinaryTest:
		n := testOps(t.X) + testOps(t.Y)
		if t.Op == syntax.AndTest || t.Op == syntax.OrTest {
			n++
		}
		return n
	case *syntax.UnaryTest:
		return testOps(t.X)
	case *syntax.ParenTest:
		return testOps(t.X)
	}
	return 0
}

// arithmOps counts the && and || of an arithmetic expression.
func arithmOps(x syntax.ArithmExpr) int {
	switch a := x.(type) {
	case *syntax.BinaryArithm:
		n := arithmOps(a.X) + arithmOps(a.Y)
		if a.Op == syntax.AndArit || a.Op == syntax.OrArit {
			n++
		}
		return n
	case *syntax.UnaryArithm:
		return arithmOps(a.X)
	case *syntax.ParenArithm:
		return arithmOps(a.X)
	}
	return 0
}

// strictMode reports a script that does not stop on errors: errexit
// (set -e), nounset (set -u) and, in bash, ksh and zsh, pipefail. A script
// is a file with a shebang; a library, sourced by scripts, has none and
// inherits their options. The options count when the shebang passes them
// (#!/bin/bash -eu) or when a top-level set turns them on.
func (in *Inspector) strictMode() {
	all := Lines(in.Src)
	if len(all) == 0 || !strings.HasPrefix(all[0], "#!") {
		return
	}
	shebang := strings.Fields(strings.TrimPrefix(all[0], "#!"))
	want := []string{"errexit", "nounset"}
	for _, f := range shebang {
		switch strings.TrimSuffix(f[strings.LastIndex(f, "/")+1:], "\r") {
		case "bash", "ksh", "zsh", "mksh":
			want = append(want, "pipefail")
		}
	}
	on := map[string]bool{}
	SetOptions(shebang, on)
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
	var missing []string
	for _, opt := range want {
		if !on[opt] {
			missing = append(missing, opt)
		}
	}
	if len(missing) == 0 {
		return
	}
	fix := "set -eu"
	if len(want) == 3 {
		fix = "set -euo pipefail"
	}
	in.found = append(in.found, Finding{
		Rule: "strict-mode", Location: Location{Path: in.File.Path, Line: 1},
		Message: fmt.Sprintf("script does not set %s: an error does not stop it; start it with %s", strings.Join(missing, ", "), fix),
	})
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
