package argumentcountmismatch

import (
	"fmt"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "argument-count-mismatch",
		Summary:        "a call passes more or fewer arguments than the function reads",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(deadcodeArgumentCount)
}

// deadcodeParams is how a function reads its positional parameters.
type deadcodeParams struct {
	// variadic: it reads $@, $*, $#, ${!i}, or shifts, sets or parses them
	// (shift, set, getopts): it takes any number of arguments.
	variadic bool
	// highest is the highest $N it reads, in any form.
	highest int
	// required is the highest $N it reads plainly: not in a test, with no
	// default (${N:-}), not its length (${#N}).
	required int
}

// deadcodeReadParams reads the parameters of a function, outside the
// functions it declares. defined are the functions of the project: a
// parameter passed whole to one of them ("$4") is that function's to
// require or not.
func deadcodeReadParams(fn *syntax.FuncDecl, defined map[string]bool) deadcodeParams {
	var p deadcodeParams
	tested := map[*syntax.ParamExp]bool{}
	optional := map[int]bool{}
	var plain []int
	check.WalkBody(fn, false, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.TestClause:
			syntax.Walk(c, func(n syntax.Node) bool {
				if pe, ok := n.(*syntax.ParamExp); ok {
					tested[pe] = true
				}
				return true
			})
		case *syntax.CallExpr:
			if len(c.Args) == 0 {
				return true
			}
			switch name, _ := check.Static(c.Args[0]); name {
			case "shift", "set", "getopts", "eval":
				// eval reads parameters inside strings: eval "$1=\$2".
				p.variadic = true
			default:
				if defined[name] {
					for _, w := range c.Args[1:] {
						if k := deadcodeWholeParam(w); k > 0 {
							optional[k] = true
						}
					}
				}
			case "[", "test":
				for _, w := range c.Args[1:] {
					syntax.Walk(w, func(n syntax.Node) bool {
						if pe, ok := n.(*syntax.ParamExp); ok {
							tested[pe] = true
						}
						return true
					})
				}
			}
		case *syntax.ParamExp:
			if c.Param == nil {
				return true
			}
			switch v := c.Param.Value; v {
			case "@", "*", "#":
				p.variadic = true
			default:
				k, err := strconv.Atoi(v)
				if err != nil || k == 0 {
					if c.Excl {
						p.variadic = true // ${!i}
					}
					return true
				}
				if c.Excl {
					p.variadic = true
				}
				p.highest = max(p.highest, k)
				if tested[c] || c.Exp != nil || c.Length || c.Repl != nil || c.Slice != nil || c.Index != nil {
					optional[k] = true
				} else {
					plain = append(plain, k)
				}
			}
		}
		return true
	})
	// A parameter tested or defaulted anywhere is optional everywhere:
	// if [[ -n $2 ]]; then echo "$2"; fi.
	for _, k := range plain {
		if !optional[k] {
			p.required = max(p.required, k)
		}
	}
	return p
}

// deadcodeWholeParam returns N when a word is "$N" or $N alone, 0 otherwise.
func deadcodeWholeParam(w *syntax.Word) int {
	if len(w.Parts) != 1 {
		return 0
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok && len(dq.Parts) == 1 {
		part = dq.Parts[0]
	}
	pe, ok := part.(*syntax.ParamExp)
	if !ok || pe.Param == nil || pe.Exp != nil || pe.Length || pe.Index != nil || pe.Slice != nil || pe.Repl != nil {
		return 0
	}
	k, _ := strconv.Atoi(pe.Param.Value)
	return k
}

// deadcodeArgs counts the arguments of a call: least, the words that are
// one argument for sure (literal, or double-quoted); most, all the words,
// or -1 when one may expand to several (unquoted $x, "${a[@]}", a glob).
func deadcodeArgs(words []*syntax.Word) (least, most int) {
	countable := true
	for _, w := range words {
		if deadcodeOneArg(w) {
			least++
		} else {
			countable = false
		}
	}
	if !countable {
		return least, -1
	}
	return least, least
}

// deadcodeOneArg reports whether a word is exactly one argument: no
// unquoted expansion, no glob, no "$@" nor "${a[@]}".
func deadcodeOneArg(w *syntax.Word) bool {
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			if strings.ContainsAny(p.Value, "*?[") {
				return false
			}
		case *syntax.SglQuoted:
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if pe, ok := inner.(*syntax.ParamExp); ok {
					if pe.Param != nil && (pe.Param.Value == "@" || pe.Param.Value == "*") {
						return false
					}
					if pe.Index != nil {
						return false // "${a[@]}"
					}
				}
			}
		default:
			return false
		}
	}
	return true
}

// deadcodeArgumentCount reports calls that pass more arguments than the
// function reads, or fewer than it needs. Only functions with a fixed
// number of arguments are checked (no $@, $*, $#, shift, set, getopts),
// defined once among the files loaded with the call, and only the calls
// by name whose arguments can be counted for sure.
func deadcodeArgumentCount(p *check.Workspace) {
	if !p.On("argument-count-mismatch") {
		return
	}
	type call struct {
		file        *check.ProjectFile
		expr        *syntax.CallExpr
		fn          *syntax.FuncDecl
		least, most int
	}
	var calls []call
	seen := map[*syntax.CallExpr]bool{}
	for _, group := range check.DeadcodeGroups(p.Files) {
		caller := group[0]
		defs := map[string][]*syntax.FuncDecl{}
		for _, f := range group {
			for _, fn := range check.FuncDecls(f.Tree) {
				if fn.Name != nil {
					defs[fn.Name.Value] = append(defs[fn.Name.Value], fn)
				}
			}
		}
		syntax.Walk(caller.Tree, func(n syntax.Node) bool {
			c, ok := n.(*syntax.CallExpr)
			if !ok || len(c.Args) == 0 || seen[c] {
				return true
			}
			name, _ := check.Static(c.Args[0])
			if ds := defs[name]; len(ds) == 1 {
				seen[c] = true
				least, most := deadcodeArgs(c.Args[1:])
				calls = append(calls, call{caller, c, ds[0], least, most})
			}
			return true
		})
	}
	// given is, per function, the most arguments a call may pass: a
	// parameter some call passes is optional for the others (usage 1, and
	// usage alone).
	given := map[*syntax.FuncDecl]int{}
	for _, c := range calls {
		n := c.most
		if n < 0 {
			n = int(^uint(0) >> 1)
		}
		given[c.fn] = max(given[c.fn], n)
	}
	defined := map[string]bool{}
	for _, f := range p.Files {
		for _, fn := range check.FuncDecls(f.Tree) {
			if fn.Name != nil {
				defined[fn.Name.Value] = true
			}
		}
	}
	params := map[*syntax.FuncDecl]deadcodeParams{}
	for _, c := range calls {
		pp, ok := params[c.fn]
		if !ok {
			pp = deadcodeReadParams(c.fn, defined)
			params[c.fn] = pp
		}
		if pp.variadic {
			continue
		}
		name := c.fn.Name.Value
		var msg string
		switch {
		case c.least > pp.highest && pp.highest == 0:
			msg = fmt.Sprintf("%s is called with %d arguments but reads none: remove them, or use them", name, c.least)
		case c.least > pp.highest:
			msg = fmt.Sprintf("%s is called with %d arguments but reads only up to $%d: remove the extra ones, or use them", name, c.least, pp.highest)
		case c.most >= 0 && c.most < pp.required && given[c.fn] < pp.required:
			msg = fmt.Sprintf("%s reads $%d but is called with %d arguments: pass them all, or give $%d a default", name, pp.required, c.most, pp.required)
		default:
			continue
		}
		p.Add(c.file, "argument-count-mismatch", int(c.expr.Pos().Line()), int(c.expr.Pos().Col()), 1, msg)
	}
}
