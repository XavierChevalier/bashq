package shadowedvariable

import (
	"fmt"
	"sort"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "shadowed-variable",
		Summary:        "a local hides a global from the functions it calls",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicShadowedVariable)
}

// logicScope is what one function does with variables.
type logicScope struct {
	locals map[string]syntax.Pos // declared local, where
	used   map[string]bool       // read or assigned
	calls  map[string]bool       // functions it calls
}

// logicShadowedVariable reports a local that hides a global from the
// functions its function calls. Bash scopes are dynamic: while run, which
// declares local count, calls bump, bump's count is run's local, not the
// global count it means to change or read.
//
// A local named like a global is not reported on its own: that is what
// local is for. It is reported when a function called from there (directly
// or not, in the same file) uses the global without declaring it local.
func logicShadowedVariable(in *check.Inspector) {
	if !in.On("shadowed-variable") {
		return
	}
	globals := logicTopLevelAssigned(in.Tree)
	scopes := map[string]*logicScope{}
	var order []string
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		scopes[fn.Name.Value] = logicScopeOf(fn)
		order = append(order, fn.Name.Value)
	}
	for _, name := range order {
		f := scopes[name]
		var locals []string
		for x := range f.locals {
			locals = append(locals, x)
		}
		sort.Slice(locals, func(i, j int) bool { return f.locals[locals[i]].Offset() < f.locals[locals[j]].Offset() })
		for _, x := range locals {
			if !globals[x] {
				continue
			}
			if user := logicGlobalUser(scopes, name, x); user != "" {
				in.Add("shadowed-variable", f.locals[x], 1, fmt.Sprintf("local %s in %s hides the global %s that %s uses: rename one of them", x, name, x, user))
			}
		}
	}
}

// logicGlobalUser returns a function called from caller, directly or not,
// that uses the variable x without declaring it local, or "". The search
// does not go past a function that declares x local itself.
func logicGlobalUser(scopes map[string]*logicScope, caller, x string) string {
	seen := map[string]bool{caller: true}
	queue := []string{caller}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		var callees []string
		for c := range scopes[cur].calls {
			callees = append(callees, c)
		}
		sort.Strings(callees)
		for _, g := range callees {
			sc, ok := scopes[g]
			if !ok || seen[g] {
				continue
			}
			seen[g] = true
			if _, local := sc.locals[x]; local {
				continue
			}
			if sc.used[x] {
				return g
			}
			queue = append(queue, g)
		}
	}
	return ""
}

// logicScopeOf collects the locals, the variables used and the calls of a
// function, without its nested functions.
func logicScopeOf(fn *syntax.FuncDecl) *logicScope {
	sc := &logicScope{locals: map[string]syntax.Pos{}, used: map[string]bool{}, calls: map[string]bool{}}
	check.WalkBody(fn, false, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.DeclClause:
			global := false
			for _, a := range c.Args {
				if a.Name == nil {
					if v, _ := check.Static(a.Value); strings.HasPrefix(v, "-") && strings.Contains(v, "g") {
						global = true
					}
				}
			}
			switch c.Variant.Value {
			case "local", "declare", "typeset":
				if !global {
					for _, a := range c.Args {
						if a.Name != nil {
							if _, ok := sc.locals[a.Name.Value]; !ok {
								sc.locals[a.Name.Value] = a.Pos()
							}
						}
					}
				}
			}
		case *syntax.Assign:
			if c.Name != nil {
				sc.used[c.Name.Value] = true
			}
		case *syntax.ParamExp:
			if c.Param != nil {
				sc.used[c.Param.Value] = true
			}
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				sc.used[it.Name.Value] = true
			}
		case *syntax.Word:
			// Arithmetic names: (( count++ ))
			if v := c.Lit(); check.Identifier.MatchString(v) {
				sc.used[v] = true
			}
		case *syntax.CallExpr:
			if len(c.Args) > 0 {
				if name, ok := check.Static(c.Args[0]); ok {
					sc.calls[name] = true
				}
			}
		}
		return true
	})
	return sc
}

// logicTopLevelAssigned returns the variables assigned outside functions.
func logicTopLevelAssigned(tree *syntax.File) map[string]bool {
	out := map[string]bool{}
	syntax.Walk(tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.Assign:
			if c.Name != nil {
				out[c.Name.Value] = true
			}
		case *syntax.ForClause:
			if it, ok := c.Loop.(*syntax.WordIter); ok {
				out[it.Name.Value] = true
			}
		}
		return true
	})
	return out
}
