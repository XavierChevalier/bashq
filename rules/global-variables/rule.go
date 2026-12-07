package globalvariables

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "global-variables",
		Summary:        "a file has too many global variables",
		Kind:           check.Measure,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultMax:     20,
	})
	check.RegisterFileCheck(complexityGlobals)
}

// complexityGlobals counts the global variables of a file
// (global-variables): the names assigned outside functions (plain
// assignments, declare, typeset, export, for loops), and those declared
// with declare -g in a function, each name once. Names made readonly are
// constants, not state, and do not count; nor does code in a subshell.
func complexityGlobals(in *check.Inspector) {
	if !in.On("global-variables") {
		return
	}
	globals := map[string]bool{}
	constants := map[string]bool{}
	syntax.Walk(in.Tree, func(node syntax.Node) bool {
		switch c := node.(type) {
		case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
			return false
		case *syntax.FuncDecl:
			// readonly in a function makes the global constant, unless the
			// function declared the name local.
			locals := map[string]bool{}
			var readonly []*syntax.DeclClause
			syntax.Walk(c.Body, func(n syntax.Node) bool {
				d, ok := n.(*syntax.DeclClause)
				switch {
				case !ok:
				case complexityDeclHas(d, 'g'):
					complexityDeclNames(d, globals, constants)
				case d.Variant.Value == "readonly":
					readonly = append(readonly, d)
				default: // local, and declare or typeset without -g
					complexityDeclNames(d, locals, map[string]bool{})
				}
				return true
			})
			for _, d := range readonly {
				for _, a := range d.Args {
					if a.Name != nil && !locals[a.Name.Value] {
						constants[a.Name.Value] = true
					}
				}
			}
			return false
		case *syntax.DeclClause:
			if c.Variant.Value != "local" {
				complexityDeclNames(c, globals, constants)
			}
			return false
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				for _, a := range c.Assigns {
					globals[a.Name.Value] = true
				}
			}
		case *syntax.ForClause:
			if iter, ok := c.Loop.(*syntax.WordIter); ok {
				globals[iter.Name.Value] = true
			}
		}
		return true
	})
	n := 0
	for name := range globals {
		if !constants[name] {
			n++
		}
	}
	in.AddFile("global-variables", n, fmt.Sprintf("file has %d global variables: pass values as arguments, or make the constants readonly", n))
}

// complexityDeclHas reports whether a declare clause has an option letter
// (declare -g, declare -rx).
func complexityDeclHas(d *syntax.DeclClause, letter byte) bool {
	for _, a := range d.Args {
		if a.Name != nil || !a.Naked {
			continue
		}
		if v, ok := check.Static(a.Value); ok && strings.HasPrefix(v, "-") && strings.IndexByte(v, letter) > 0 {
			return true
		}
	}
	return false
}

// complexityDeclNames adds the names a declare clause declares to globals,
// and to constants too when it makes them readonly.
func complexityDeclNames(d *syntax.DeclClause, globals, constants map[string]bool) {
	readonly := d.Variant.Value == "readonly" || complexityDeclHas(d, 'r')
	for _, a := range d.Args {
		if a.Name == nil {
			continue
		}
		globals[a.Name.Value] = true
		if readonly {
			constants[a.Name.Value] = true
		}
	}
}
