package magicnumber

import (
	"fmt"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "magic-number",
		Summary:        "a number with no name",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(conventionsMagicNumber)
}

// conventionsMagicNumber reports the numbers of a computation or a
// comparison that have no name: (( tries > 5 )), [[ $n -ge 30 ]]. 0, 1 and
// 2 (and -1) are not magic, nor is a number assigned to a variable, which
// names it ((( max = 5 ))), nor one compared with $# or $?, the count of
// arguments and a status. Indexes, exit statuses and the arguments of
// commands (sleep 5) are not computations and are not read. A quoted
// expression of let (let 'n = x * 8') is read too, its findings on the word.
func conventionsMagicNumber(in *check.Inspector) {
	if !in.On("magic-number") {
		return
	}
	var at syntax.Pos // set while reading a quoted let expression: where it is
	report := func(w *syntax.Word) {
		v, ok := check.Static(w)
		if !ok {
			return
		}
		n, err := strconv.Atoi(v)
		if err != nil || (n >= -1 && n <= 2) {
			return
		}
		pos := w.Pos()
		if at.IsValid() {
			pos = at
		}
		in.Add("magic-number", pos, 1, fmt.Sprintf("%s is a magic number: name it with a readonly constant", v))
	}
	var arithm func(x syntax.ArithmExpr)
	arithm = func(x syntax.ArithmExpr) {
		switch a := x.(type) {
		case *syntax.Word:
			report(a)
		case *syntax.BinaryArithm:
			if _, literal := a.Y.(*syntax.Word); literal && a.Op == syntax.Assgn {
				arithm(a.X)
				return // max = 5 names the number
			}
			x, _ := a.X.(*syntax.Word)
			y, _ := a.Y.(*syntax.Word)
			if conventionsCountOrStatus(x) || conventionsCountOrStatus(y) {
				return // $# == 3, $? == 5
			}
			arithm(a.X)
			arithm(a.Y)
		case *syntax.UnaryArithm:
			arithm(a.X)
		case *syntax.ParenArithm:
			arithm(a.X)
		}
	}
	compare := func(x, y *syntax.Word) {
		if conventionsCountOrStatus(x) || conventionsCountOrStatus(y) {
			return
		}
		report(x)
		report(y)
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.ArithmCmd:
			arithm(c.X)
		case *syntax.ArithmExp:
			arithm(c.X)
		case *syntax.LetClause:
			for _, x := range c.Exprs {
				if q := conventionsQuotedArithm(x); q != nil {
					at = x.Pos()
					arithm(q)
					at = syntax.Pos{}
					continue
				}
				arithm(x)
			}
		case *syntax.CStyleLoop:
			for _, x := range []syntax.ArithmExpr{c.Init, c.Cond, c.Post} {
				if x != nil {
					arithm(x)
				}
			}
		case *syntax.BinaryTest:
			switch c.Op {
			case syntax.TsEql, syntax.TsNeq, syntax.TsLss, syntax.TsLeq, syntax.TsGtr, syntax.TsGeq:
				x, okX := c.X.(*syntax.Word)
				y, okY := c.Y.(*syntax.Word)
				if okX && okY {
					compare(x, y)
				}
			}
		case *syntax.CallExpr:
			if name, _ := check.Static(check.ConventionsFirstWord(c)); name == "[" || name == "test" {
				for i := 2; i+1 < len(c.Args); i++ {
					switch op, _ := check.Static(c.Args[i]); op {
					case "-eq", "-ne", "-lt", "-le", "-gt", "-ge":
						compare(c.Args[i-1], c.Args[i+1])
					}
				}
			}
		}
		return true
	})
}

// conventionsCountOrStatus reports whether a word is $# or $?, quoted or
// not: the count of arguments and the status of a command, which are
// compared with plain numbers ($? -ge 128).
func conventionsCountOrStatus(w *syntax.Word) bool {
	if w == nil || len(w.Parts) != 1 {
		return false
	}
	part := w.Parts[0]
	if dq, ok := part.(*syntax.DblQuoted); ok && len(dq.Parts) == 1 {
		part = dq.Parts[0]
	}
	p, ok := part.(*syntax.ParamExp)
	return ok && p.Param != nil && (p.Param.Value == "#" || p.Param.Value == "?")
}

// conventionsQuotedArithm parses an argument of let that is quoted, as in
// let 'n = x * 8', which bash reads as an expression: nil for anything else.
func conventionsQuotedArithm(x syntax.ArithmExpr) syntax.ArithmExpr {
	w, ok := x.(*syntax.Word)
	if !ok || len(w.Parts) == 0 {
		return nil
	}
	if _, lit := w.Parts[0].(*syntax.Lit); lit && len(w.Parts) == 1 {
		return nil
	}
	v, ok := check.Static(w)
	if !ok {
		return nil
	}
	q, err := syntax.NewParser().Arithmetic(strings.NewReader(v))
	if err != nil {
		return nil
	}
	return q
}
