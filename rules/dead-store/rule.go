package deadstore

import (
	"fmt"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "dead-store",
		Summary:        "a value is assigned, then overwritten before it is read",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(deadcodeDeadStore)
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
func deadcodeDeadStore(in *check.Inspector) {
	if !in.On("dead-store") {
		return
	}
	scan := func(stmts []*syntax.Stmt) {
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
					in.Add("dead-store", s.Pos(), 1, fmt.Sprintf("the value of %s is overwritten before it is read: remove this assignment", name))
					break
				}
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.File:
			scan(c.Stmts)
		case *syntax.Block:
			scan(c.Stmts)
		case *syntax.Subshell:
			scan(c.Stmts)
		case *syntax.IfClause:
			scan(c.Then)
		case *syntax.WhileClause:
			scan(c.Do)
		case *syntax.ForClause:
			scan(c.Do)
		case *syntax.CaseItem:
			scan(c.Stmts)
		case *syntax.CmdSubst:
			scan(c.Stmts)
		}
		return true
	})
}
