package globwithoutnullglob

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "glob-without-nullglob",
		Summary:        "a loop over a glob runs once on the pattern when nothing matches",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicGlobWithoutNullglob)
}

// logicGlobWithoutNullglob reports a for loop over a glob (for f in *.log)
// in a file that never sets nullglob or failglob, when the body does not
// start by checking the file exists: with no match, bash runs the body once
// with the pattern itself, *.log, as the file name.
func logicGlobWithoutNullglob(in *check.Inspector) {
	if !in.On("glob-without-nullglob") || logicSetsNullglob(in.Tree) {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		loop, ok := n.(*syntax.ForClause)
		if !ok {
			return true
		}
		iter, ok := loop.Loop.(*syntax.WordIter)
		if !ok {
			return true
		}
		for _, w := range iter.Items {
			if !logicHasGlob(w) {
				continue
			}
			if len(loop.Do) > 0 && logicChecksExists(loop.Do[0], iter.Name.Value) {
				return true
			}
			in.Add("glob-without-nullglob", loop.ForPos, 1, "with no match, the loop runs once on the pattern itself: shopt -s nullglob, or start the body with [[ -e $"+iter.Name.Value+" ]] || continue")
			return true
		}
		return true
	})
}

// logicSetsNullglob reports whether a file runs shopt -s nullglob or
// failglob anywhere.
func logicSetsNullglob(tree *syntax.File) bool {
	found := false
	syntax.Walk(tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) < 3 {
			return !found
		}
		if name, _ := check.Static(c.Args[0]); name != "shopt" {
			return !found
		}
		set := false
		for _, w := range c.Args[1:] {
			switch v, _ := check.Static(w); v {
			case "-s":
				set = true
			case "nullglob", "failglob":
				found = found || set
			}
		}
		return !found
	})
	return found
}

// logicHasGlob reports whether a word holds an unquoted glob: *, ?, [ or
// an extended glob.
func logicHasGlob(w *syntax.Word) bool {
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			if strings.ContainsAny(p.Value, "*?[") {
				return true
			}
		case *syntax.ExtGlob:
			return true
		}
	}
	return false
}

// logicChecksExists reports whether a statement tests a path built from
// the variable name: [[ -e $f ]] || continue, if [ -f "$f" ]; then.
func logicChecksExists(s *syntax.Stmt, name string) bool {
	found := false
	mentions := func(node syntax.Node) bool {
		m := false
		syntax.Walk(node, func(n syntax.Node) bool {
			if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil && p.Param.Value == name {
				m = true
			}
			return !m
		})
		return m
	}
	syntax.Walk(s, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.UnaryTest:
			if check.LogicFileTests[c.Op.String()] && mentions(c.X) {
				found = true
			}
		case *syntax.CallExpr:
			if len(c.Args) >= 3 {
				if name, _ := check.Static(c.Args[0]); name == "[" || name == "test" {
					for i, w := range c.Args[1 : len(c.Args)-1] {
						if v, _ := check.Static(w); check.LogicFileTests[v] && mentions(c.Args[i+2]) {
							found = true
						}
					}
				}
			}
		}
		return !found
	})
	return found
}
