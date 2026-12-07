package retrywithoutbackoff

import (
	"regexp"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "retry-without-backoff",
		Summary:        "a retry loop waits the same time between tries",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityRetryWithoutBackoff)
}

// reliabilityRetryWithoutBackoff reports the sleeps of constant duration in
// retry loops: loops that run until a command succeeds (until cmd, or a
// break inside). Each try then comes as fast as the last, which keeps
// hammering a service that is struggling. A sleep whose duration is an
// expansion ($((attempt * 2)), "$delay") is taken as a backoff. A loop
// with no break and a test as condition (while [[ $i -lt 5 ]]) paces
// work, it does not retry, and is not reported.
func reliabilityRetryWithoutBackoff(in *check.Inspector) {
	if !in.On("retry-without-backoff") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		var cond, body []*syntax.Stmt
		until := false
		switch c := n.(type) {
		case *syntax.WhileClause:
			cond, body, until = c.Cond, c.Do, c.Until
		case *syntax.ForClause:
			body = c.Do
		default:
			return true
		}
		var sleeps []*syntax.CallExpr
		breaks := false
		for _, s := range body {
			syntax.Walk(s, func(n syntax.Node) bool {
				switch c := n.(type) {
				case *syntax.WhileClause, *syntax.ForClause, *syntax.FuncDecl:
					return false // their own loops
				case *syntax.CallExpr:
					switch name, args := check.Command(c); name {
					case "break":
						breaks = true
					case "sleep":
						if len(args) == 1 {
							if v, ok := check.Static(args[0]); ok && reliabilityDuration.MatchString(v) {
								sleeps = append(sleeps, c)
							}
						}
					}
				}
				return true
			})
		}
		retry := breaks || (until && len(cond) == 1 && !reliabilityIsTest(cond[0]))
		if !retry {
			return true
		}
		for _, c := range sleeps {
			v, _ := check.Static(c.Args[len(c.Args)-1])
			in.Add("retry-without-backoff", c.Pos(), 1, "retry waits a constant "+v+" between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt))")
		}
		return true
	})
}

// reliabilityIsTest reports whether a statement is a test ([[ ]], (( )),
// [ ], test) rather than a command that does something.
func reliabilityIsTest(s *syntax.Stmt) bool {
	switch c := s.Cmd.(type) {
	case *syntax.TestClause, *syntax.ArithmCmd:
		return true
	case *syntax.CallExpr:
		name, _ := check.Static(check.ReliabilityFirst(c))
		return name == "[" || name == "test"
	}
	return false
}

// reliabilityDuration matches a sleep duration: 2, 0.5, 2s, 1m.
var reliabilityDuration = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?[smhd]?$`)
