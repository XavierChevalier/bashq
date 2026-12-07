package readwithoutifs

import (
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "read-without-ifs",
		Summary:        "while read without IFS= trims the lines",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicReadWithoutIFS)
}

// logicReadWithoutIFS reports while read into one variable without IFS=:
// read trims the blanks at both ends of every line (and with no -r, eats
// backslashes). With several variables, splitting on IFS is the point and
// nothing is reported; nor is read -a.
func logicReadWithoutIFS(in *check.Inspector) {
	if !in.On("read-without-ifs") {
		return
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		loop, ok := n.(*syntax.WhileClause)
		if !ok {
			return true
		}
		for _, s := range loop.Cond {
			syntax.Walk(s, func(n syntax.Node) bool {
				c, ok := n.(*syntax.CallExpr)
				if !ok || len(c.Args) == 0 {
					return true
				}
				if name, _ := check.Static(c.Args[0]); name != "read" {
					return true
				}
				for _, a := range c.Assigns {
					if a.Name != nil && a.Name.Value == "IFS" {
						return true
					}
				}
				for _, w := range c.Args[1:] {
					if v, _ := check.Static(w); strings.HasPrefix(v, "-") && strings.Contains(v, "a") {
						return true // read -a: an array, split on purpose
					}
				}
				if names := check.AssignedBy("read", c.Args[1:]); len(names) == 1 {
					v, _ := check.Static(names[0])
					in.Add("read-without-ifs", c.Pos(), 1, "read trims the blanks around each line: write while IFS= read -r "+v)
				}
				return true
			})
		}
		return true
	})
}
