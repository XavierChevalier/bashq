package elseafterreturn

import (
	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "else-after-return",
		Summary:        "an else after a branch that returns or exits",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(deadcodeElseAfterReturn)
}

// deadcodeJumps reports whether a block ends with return, exit, break or
// continue, also inside a { … } group.
func deadcodeJumps(stmts []*syntax.Stmt) bool {
	if len(stmts) == 0 {
		return false
	}
	last := stmts[len(stmts)-1]
	if b, ok := last.Cmd.(*syntax.Block); ok && !last.Negated && !last.Background {
		return deadcodeJumps(b.Stmts)
	}
	switch name, _ := check.DeadcodeCall(last); name {
	case "return", "exit", "break", "continue":
		return true
	}
	return false
}

// deadcodeElseAfterReturn reports an else after branches that all leave:
// its body can follow the if, one level less indented.
func deadcodeElseAfterReturn(in *check.Inspector) {
	if !in.On("else-after-return") {
		return
	}
	elifs := map[*syntax.IfClause]bool{}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.IfClause)
		if !ok || elifs[c] || !c.ThenPos.IsValid() {
			return true
		}
		all := true
		e := c
		for ; e != nil && e.ThenPos.IsValid(); e = e.Else {
			if e != c {
				elifs[e] = true
			}
			if !deadcodeJumps(e.Then) {
				all = false
			}
		}
		if all && e != nil {
			in.Add("else-after-return", e.Position, 1, "else after a branch that leaves: move its body after the fi")
		}
		return true
	})
}
