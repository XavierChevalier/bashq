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
	fns := check.FuncDecls(in.Tree)
	for _, fn := range fns {
		if fn.Name == nil {
			continue
		}
		outer := map[string]bool{}
		for _, around := range fns {
			if around != fn && within(fn, around) && calledOnlyIn(in.Tree, fns, fn.Name.Value, around) {
				localNames(around, outer)
			}
		}
		missingLocal(in, fn, outer)
	}
}

func within(n, around syntax.Node) bool {
	return around.Pos().Offset() <= n.Pos().Offset() && n.End().Offset() <= around.End().Offset()
}

// calledOnlyIn reports whether a function declared in another one is called
// there and nowhere else. A call in a function that declares its own function
// of that name is a call of that one.
func calledOnlyIn(tree *syntax.File, fns []*syntax.FuncDecl, name string, around *syntax.FuncDecl) bool {
	inside, outside := false, false
	syntax.Walk(tree, func(n syntax.Node) bool {
		w, ok := n.(*syntax.Word)
		if !ok {
			return true
		}
		if v, ok := check.Static(w); !ok || v != name {
			return true
		}
		if within(w, around) {
			inside = true
			return true
		}
		for _, fn := range fns {
			if fn.Name != nil && fn.Name.Value == name && !within(fn, around) {
				for _, other := range fns {
					if other != fn && within(fn, other) && within(w, other) {
						return true
					}
				}
			}
		}
		outside = true
		return true
	})
	return inside && !outside
}

// localNames adds the variables a function declares local to names.
func localNames(fn *syntax.FuncDecl, names map[string]bool) {
	check.WalkBody(fn, true, func(n syntax.Node) bool {
		d, ok := n.(*syntax.DeclClause)
		if !ok || d.Variant.Value == "export" || d.Variant.Value == "readonly" || strings.Contains(check.ConventionsDeclFlags(d), "g") {
			return true
		}
		for _, a := range d.Args {
			if a.Name != nil {
				names[a.Name.Value] = true
			}
		}
		return true
	})
}

// missingLocal reports the variables a function assigns but never declares
// with local, declare or typeset (or export, readonly, declare -g, which
// make a global on purpose). Bash variables are global unless declared
// local: the assignment changes, or creates, a variable of the caller.
//
// Names without a lowercase letter are skipped: by convention (Google's
// shell style guide) they are globals and environment variables, set on
// purpose. So is code that runs in a subshell, where nothing leaks, and so are
// the names in outer, local to the function this one is declared in and called
// from: the assignment sets that local.
func missingLocal(in *check.Inspector, fn *syntax.FuncDecl, outer map[string]bool) {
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
		if declared[a.name] || outer[a.name] || reported[a.name] {
			continue
		}
		reported[a.name] = true
		in.Add("missing-local", a.pos, 1, fmt.Sprintf("%s is assigned without local: it leaks out of %s", a.name, fn.Name.Value))
	}
}
