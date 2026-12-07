package onestatementperline

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "one-statement-per-line",
		Summary:        "several commands on one line, separated by ;",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(layoutOneStatementPerLine)
}

// layoutOneStatementPerLine reports two statements of one list on the same
// line: `cd build; make`, a loop body `do a; b; done`. A group that fits on
// one line is one unit and is not reported: a function body
// (`die() { echo "$*" >&2; exit 1; }`), a `{ …; }` or `( …; )`, a case
// branch (`-h) usage; exit 0 ;;`), a command substitution. One finding per
// line.
func layoutOneStatementPerLine(in *check.Inspector) {
	if !in.On("one-statement-per-line") {
		return
	}
	reported := map[uint]bool{}
	check := func(stmts []*syntax.Stmt) {
		for i := 1; i < len(stmts); i++ {
			line := stmts[i].Pos().Line()
			if line == stmts[i-1].End().Line() && !reported[line] {
				reported[line] = true
				in.Add("one-statement-per-line", stmts[i].Pos(), 1, "several commands on one line: put each on its own line")
			}
		}
	}
	oneLine := func(n syntax.Node) bool { return n.Pos().Line() == n.End().Line() }
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.File:
			check(c.Stmts)
		case *syntax.Block:
			if !oneLine(c) {
				check(c.Stmts)
			}
		case *syntax.Subshell:
			if !oneLine(c) {
				check(c.Stmts)
			}
		case *syntax.IfClause:
			check(c.Then)
		case *syntax.WhileClause:
			check(c.Do)
		case *syntax.ForClause:
			check(c.Do)
		}
		return true
	})
}
