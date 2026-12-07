package arithmeticerrexit

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "arithmetic-errexit",
		Summary:        "(( … )) stops a set -e script when its value is 0",
		Kind:           check.Count,
		Severity:       "error",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicArithmeticErrexit)
}

// logicErrexit reports whether a script turns errexit on: in its shebang
// (#!/bin/bash -e) or with a set at its top level.
func logicErrexit(in *check.Inspector) bool {
	on := map[string]bool{}
	if len(in.Lines) > 0 && strings.HasPrefix(in.Lines[0], "#!") {
		check.SetOptions(strings.Fields(strings.TrimPrefix(in.Lines[0], "#!")), on)
	}
	for _, s := range in.Tree.Stmts {
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			continue
		}
		if name, _ := check.Static(c.Args[0]); name != "set" {
			continue
		}
		var args []string
		for _, w := range c.Args[1:] {
			v, _ := check.Static(w)
			args = append(args, v)
		}
		check.SetOptions(args, on)
	}
	return on["errexit"]
}

// logicArithmeticErrexit reports, in a script with set -e, an arithmetic
// command whose value can be 0: (( i++ )) when i is 0, (( n = 0 )),
// (( a - b )), let i++. A value of 0 is a status of 1, and set -e stops the
// script there. Comparisons ((( a < b ))) and logical tests are left alone:
// written as statements they are asserts, stopping is what they mean. So
// are commands in a condition or a list (|| true), and pre-increments
// ((( ++i )), 0 only when i was -1).
func logicArithmeticErrexit(in *check.Inspector) {
	if !in.On("arithmetic-errexit") || !logicErrexit(in) {
		return
	}
	report := func(pos syntax.Pos) {
		in.Add("arithmetic-errexit", pos, 1, "this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true")
	}
	var visit func(stmts []*syntax.Stmt)
	visit = func(stmts []*syntax.Stmt) {
		for _, s := range stmts {
			if !s.Negated {
				switch c := s.Cmd.(type) {
				case *syntax.ArithmCmd:
					if logicMayBeZero(c.X) {
						report(c.Left)
					}
				case *syntax.LetClause:
					if len(c.Exprs) > 0 && logicMayBeZero(c.Exprs[len(c.Exprs)-1]) {
						report(c.Let)
					}
				}
			}
			// Bodies run under set -e; conditions and lists do not stop it.
			switch c := s.Cmd.(type) {
			case *syntax.Block:
				visit(c.Stmts)
			case *syntax.Subshell:
				visit(c.Stmts)
			case *syntax.IfClause:
				for e := c; e != nil; e = e.Else {
					visit(e.Then)
				}
			case *syntax.WhileClause:
				visit(c.Do)
			case *syntax.ForClause:
				visit(c.Do)
			case *syntax.CaseClause:
				for _, item := range c.Items {
					visit(item.Stmts)
				}
			case *syntax.FuncDecl:
				visit([]*syntax.Stmt{c.Body})
			}
		}
	}
	visit(in.Tree.Stmts)
}

// logicMayBeZero reports whether an arithmetic expression, used as a
// command, can be 0: an assignment, a post-increment, a computation. Not a
// comparison or a logical test (an assert), nor a non-zero number.
func logicMayBeZero(x syntax.ArithmExpr) bool {
	switch a := check.LogicUnparen(x).(type) {
	case *syntax.BinaryArithm:
		switch a.Op {
		case syntax.Eql, syntax.Neq, syntax.Lss, syntax.Gtr, syntax.Leq, syntax.Geq, syntax.AndArit, syntax.OrArit:
			return false
		case syntax.Comma:
			return logicMayBeZero(a.Y)
		}
		return true
	case *syntax.UnaryArithm:
		switch a.Op {
		case syntax.Not:
			return false
		case syntax.Inc, syntax.Dec:
			return a.Post
		}
		return true
	case *syntax.Word:
		v, ok := check.Static(a)
		return !ok || strings.Trim(v, "0") == ""
	}
	return true
}
