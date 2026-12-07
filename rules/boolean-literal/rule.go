package booleanliteral

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "boolean-literal",
		Summary:        "a condition tests the words true or false",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicBooleanLiteral)
}

// logicBooleanLiteral reports the two traps of true and false in bash:
//
//   - the word alone in a test, [[ false ]], [ false ], test false: a
//     non-empty string, always true;
//   - a variable that only ever holds true or false, run as a condition,
//     if $flag: its value runs as a command, whatever it holds.
//
// [[ $flag == true ]] is the safe idiom, and is not reported.
func logicBooleanLiteral(in *check.Inspector) {
	if !in.On("boolean-literal") {
		return
	}
	isBool := func(w *syntax.Word) bool {
		v, ok := check.Static(w)
		return ok && (v == "true" || v == "false")
	}
	flags := logicBooleanVariables(in.Tree)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.TestClause:
			if w, ok := c.X.(*syntax.Word); ok && isBool(w) {
				in.Add("boolean-literal", w.Pos(), 1, "[[ "+w.Lit()+" ]] is always true: a non-empty string; run the command, or compare a variable with == "+w.Lit())
			}
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				return true
			}
			name, _ := check.Static(c.Args[0])
			if (name == "[" && len(c.Args) == 3 || name == "test" && len(c.Args) == 2) && isBool(c.Args[1]) {
				v, _ := check.Static(c.Args[1])
				test := "[ " + v + " ]"
				if name == "test" {
					test = "test " + v
				}
				in.Add("boolean-literal", c.Args[1].Pos(), 1, test+" is always true: a non-empty string; run the command, or compare a variable with = "+v)
			}
			if len(c.Assigns) == 0 && len(c.Args) == 1 {
				if v := check.LogicPlainExpansionOf(c.Args[0]); v != "" && flags[v] {
					in.Add("boolean-literal", c.Pos(), 1, "$"+v+" runs its value as a command: test it with [[ $"+v+" == true ]]")
				}
			}
		}
		return true
	})
}

// logicBooleanVariables returns the variables that are only ever assigned
// the words true or false in a file.
func logicBooleanVariables(tree *syntax.File) map[string]bool {
	flags := map[string]bool{}
	other := map[string]bool{}
	note := func(a *syntax.Assign) {
		if a.Name == nil {
			return
		}
		if v, ok := check.Static(a.Value); ok && (v == "true" || v == "false") && a.Index == nil && !a.Append {
			flags[a.Name.Value] = true
		} else if !a.Naked {
			other[a.Name.Value] = true
		}
	}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.CallExpr:
			for _, a := range c.Assigns {
				note(a)
			}
		case *syntax.DeclClause:
			for _, a := range c.Args {
				note(a)
			}
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				other[it.Name.Value] = true
			}
		}
		return true
	})
	for name := range other {
		delete(flags, name)
	}
	return flags
}
