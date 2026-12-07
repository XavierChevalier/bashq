package waitwithoutstatus

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "wait-without-status",
		Summary:        "the status of a background command is never checked",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityWaitWithoutStatus)
}

// reliabilityWaitWithoutStatus reports the waits whose status nobody reads:
// not in a condition, not followed by a read of $?, in a file without
// errexit. A wait without a pid always returns 0, so it is reported in
// any case, when the file starts background commands.
func reliabilityWaitWithoutStatus(in *check.Inspector) {
	if !in.On("wait-without-status") {
		return
	}
	jobs := false
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if s, ok := n.(*syntax.Stmt); ok && s.Background {
			jobs = true
		}
		return !jobs
	})
	if !jobs {
		return
	}
	checked := map[*syntax.CallExpr]bool{}
	mark := func(s *syntax.Stmt) {
		if c, ok := s.Cmd.(*syntax.CallExpr); ok {
			checked[c] = true
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.IfClause:
			for _, s := range c.Cond {
				mark(s)
			}
		case *syntax.WhileClause:
			for _, s := range c.Cond {
				mark(s)
			}
		case *syntax.BinaryCmd:
			if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
				mark(c.X)
				mark(c.Y)
			}
		}
		// A statement followed by a read of $?.
		for _, list := range check.ReliabilityStmtLists(n) {
			for i, s := range list[:max(len(list)-1, 0)] {
				next := list[i+1]
				if strings.Contains(string(in.Src[next.Pos().Offset():next.End().Offset()]), "$?") {
					mark(s)
				}
			}
		}
		return true
	})
	errexit := check.ReliabilityErrexit(in)
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		c, ok := n.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			return true
		}
		if name, _ := check.Static(c.Args[0]); name != "wait" {
			return true
		}
		if len(c.Args) == 1 {
			in.Add("wait-without-status", c.Pos(), 1, "wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it")
			return true
		}
		if !checked[c] && !errexit {
			in.Add("wait-without-status", c.Pos(), 1, "the status of wait is not checked: a failed background command goes unnoticed; use wait \"$pid\" || …, or set -e")
		}
		return true
	})
}
