package backgroundnotwaited

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "background-not-waited",
		Summary:        "a command runs in the background and is never waited for",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityBackgroundNotWaited)
}

// reliabilityBackgroundNotWaited reports the commands run in the background
// (cmd &) when nothing after them in the file waits for them: their
// failure goes unnoticed, and the script may end before they do.
func reliabilityBackgroundNotWaited(in *check.Inspector) {
	if !in.On("background-not-waited") {
		return
	}
	// Where the file waits for, disowns or kills its jobs.
	var handled []uint
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 0 {
			switch name, _ := check.Static(c.Args[0]); name {
			case "wait", "disown", "kill":
				handled = append(handled, c.Pos().Offset())
			}
		}
		return true
	})
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		s, ok := n.(*syntax.Stmt)
		if !ok || !s.Background || reliabilityDetached(s) {
			return true
		}
		for _, off := range handled {
			if off > s.Pos().Offset() {
				return true
			}
		}
		in.Add("background-not-waited", s.Pos(), 1, "command runs in the background and nothing waits for it: its failure goes unnoticed; wait for it, or disown it on purpose")
		return true
	})
}

// reliabilityDetached reports whether a background command detaches on
// purpose: nohup, setsid, daemonize.
func reliabilityDetached(s *syntax.Stmt) bool {
	c, ok := s.Cmd.(*syntax.CallExpr)
	if !ok || len(c.Args) == 0 {
		return false
	}
	switch name, _ := check.Static(c.Args[0]); name {
	case "nohup", "setsid", "daemonize", "start-stop-daemon":
		return true
	}
	return false
}
