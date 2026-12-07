package check

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"mvdan.cc/sh/v3/syntax"
)

// scopes finds, in every function, the variables assigned without local
// (missing-local) and the highest positional parameter read
// (function-parameters).
func (in *Inspector) scopes() {
	for _, fn := range FuncDecls(in.Tree) {
		if fn.Name == nil {
			continue
		}
		in.missingLocal(fn)
		in.parameters(fn)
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
func (in *Inspector) missingLocal(fn *syntax.FuncDecl) {
	declared := map[string]bool{}
	type assignment struct {
		name string
		pos  syntax.Pos
	}
	var assigned []assignment
	assign := func(name string, pos syntax.Pos) {
		if Identifier.MatchString(name) && strings.IndexFunc(name, unicode.IsLower) >= 0 {
			assigned = append(assigned, assignment{name, pos})
		}
	}
	WalkBody(fn, true, func(n syntax.Node) bool {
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
			name, _ := Static(c.Args[0])
			for _, w := range AssignedBy(name, c.Args[1:]) {
				v, _ := Static(w)
				assign(v, w.Pos())
			}
		case *syntax.ForClause:
			if iter, ok := c.Loop.(*syntax.WordIter); ok {
				assign(iter.Name.Value, iter.Name.Pos())
			}
		case *syntax.BinaryArithm:
			if IsArithmAssign(c.Op) {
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

func IsArithmAssign(op syntax.BinAritOperator) bool {
	switch op {
	case syntax.Assgn, syntax.AddAssgn, syntax.SubAssgn, syntax.MulAssgn, syntax.QuoAssgn, syntax.RemAssgn,
		syntax.AndAssgn, syntax.OrAssgn, syntax.XorAssgn, syntax.ShlAssgn, syntax.ShrAssgn,
		syntax.AndBoolAssgn, syntax.OrBoolAssgn, syntax.XorBoolAssgn, syntax.PowAssgn:
		return true
	}
	return false
}

// AssignedBy returns the arguments of a builtin that name the variables it
// assigns: read a b, read -a arr, mapfile lines, printf -v out, getopts
// spec opt.
func AssignedBy(builtin string, args []*syntax.Word) []*syntax.Word {
	switch builtin {
	case "read":
		return OptionNames(args, "adinNptu", "a", true)
	case "mapfile", "readarray":
		return OptionNames(args, "dnOsuCc", "", true)
	case "printf":
		return OptionNames(args, "v", "v", false)
	case "getopts":
		if len(args) >= 2 {
			return args[1:2]
		}
	}
	return nil
}

// OptionNames parses the options of a builtin. withValue lists the options
// followed by a value; the value of the options in names is a variable
// name. With operands, the arguments after the options are variable names
// too (read a b).
func OptionNames(args []*syntax.Word, withValue, names string, operands bool) []*syntax.Word {
	var out []*syntax.Word
	for i := 0; i < len(args); i++ {
		arg, ok := Static(args[i])
		if !ok {
			continue
		}
		if arg == "--" {
			if operands {
				out = append(out, args[i+1:]...)
			}
			break
		}
		if !strings.HasPrefix(arg, "-") || len(arg) < 2 {
			if operands {
				out = append(out, args[i])
			}
			continue
		}
		for j := 1; j < len(arg); j++ {
			opt := arg[j]
			if !strings.ContainsRune(withValue, rune(opt)) {
				continue
			}
			// The value is the rest of the argument, or the next one.
			// A glued value (-vname) is not a word of its own: skip it.
			if j == len(arg)-1 && i+1 < len(args) {
				i++
				if strings.ContainsRune(names, rune(opt)) {
					out = append(out, args[i])
				}
			}
			break
		}
	}
	return out
}

// parameters reports the highest positional parameter a function reads
// ($1 … $9, ${10} …): the number of arguments a caller has to get right,
// in order, with no name to help.
func (in *Inspector) parameters(fn *syntax.FuncDecl) {
	highest := 0
	WalkBody(fn, false, func(n syntax.Node) bool {
		if p, ok := n.(*syntax.ParamExp); ok && p.Param != nil {
			if k, err := strconv.Atoi(p.Param.Value); err == nil && k > highest {
				highest = k
			}
		}
		return true
	})
	if highest == 0 {
		return
	}
	in.found = append(in.found, Finding{
		Rule:     "function-parameters",
		Location: Location{Path: in.File.Path, Line: int(fn.Pos().Line()), EndLine: int(fn.End().Line())},
		Function: fn.Name.Value, Value: highest,
		Message: fmt.Sprintf("%s takes %d positional parameters", fn.Name.Value, highest),
	})
}
