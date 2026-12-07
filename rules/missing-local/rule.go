package missinglocal

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "missing-local",
		Summary:        "a function assigns a variable without local: it leaks out",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(missingLocals)
}

// missingLocals checks every function of the script.
func missingLocals(in *check.Inspector) {
	if !in.On("missing-local") {
		return
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil {
			missingLocal(in, fn)
		}
	}
}

// missingLocal reports the variables a function assigns but never declares
// with local, declare or typeset (or export, readonly, declare -g, which
// make a global on purpose). Bash variables are global unless declared
// local: the assignment changes, or creates, a variable of the caller.
//
// Names without a lowercase letter are skipped: by convention (Google's
// shell style guide) they are globals and environment variables, set on
// purpose. So is code that runs in a subshell, where nothing leaks.
func missingLocal(in *check.Inspector, fn *syntax.FuncDecl) {
	declared := map[string]bool{}
	type assignment struct {
		name string
		pos  syntax.Pos
	}
	var assigned []assignment
	assign := func(name string, pos syntax.Pos) {
		if check.Identifier.MatchString(name) && strings.IndexFunc(name, unicode.IsLower) >= 0 {
			assigned = append(assigned, assignment{name, pos})
		}
	}
	check.WalkBody(fn, true, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			for _, a := range c.Args {
				if a.Name != nil {
					declared[a.Name.Value] = true
				}
			}
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				// A prefix assignment (IFS= read) only lasts for its command.
				for _, a := range c.Assigns {
					assign(a.Name.Value, a.Pos())
				}
				return true
			}
			name, _ := check.Static(c.Args[0])
			for _, w := range check.AssignedBy(name, c.Args[1:]) {
				v, _ := check.Static(w)
				assign(v, w.Pos())
			}
		case *syntax.ForClause:
			if iter, ok := c.Loop.(*syntax.WordIter); ok {
				assign(iter.Name.Value, iter.Name.Pos())
			}
		case *syntax.BinaryArithm:
			if check.IsArithmAssign(c.Op) {
				if w, ok := c.X.(*syntax.Word); ok {
					assign(w.Lit(), w.Pos())
				}
			}
		case *syntax.UnaryArithm:
			if c.Op == syntax.Inc || c.Op == syntax.Dec {
				if w, ok := c.X.(*syntax.Word); ok {
					assign(w.Lit(), w.Pos())
				}
			}
		}
		return true
	})
	sort.SliceStable(assigned, func(i, j int) bool { return assigned[i].pos.Offset() < assigned[j].pos.Offset() })
	reported := map[string]bool{}
	for _, a := range assigned {
		if declared[a.name] || reported[a.name] {
			continue
		}
		reported[a.name] = true
		in.Add("missing-local", a.pos, 1, fmt.Sprintf("%s is assigned without local: it leaks out of %s", a.name, fn.Name.Value))
	}
}
