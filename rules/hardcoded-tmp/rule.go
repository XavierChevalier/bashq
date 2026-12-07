package hardcodedtmp

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "hardcoded-tmp",
		Summary:        "a fixed path in /tmp, which any user can create first",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(hardcodedTmp)
}

// hardcodedTmp reports fixed paths in /tmp, /var/tmp and /dev/shm. Any
// user can create the file first: a link to a file of yours, which the
// script then overwrites, or a file of theirs, which it then reads. Two
// runs at once also share it. mktemp's templates are not reported, nor
// defaults of expansions (${TMPDIR:-/tmp}), nor heredoc bodies, which are
// text.
func hardcodedTmp(in *check.Inspector) {
	if !in.On("hardcoded-tmp") {
		return
	}
	report := func(w *syntax.Word) {
		if w == nil {
			return
		}
		p := check.Prefix(w)
		for _, dir := range check.PublicDirs {
			if strings.HasPrefix(p, dir) && len(p) > len(dir) {
				in.Add("hardcoded-tmp", w.Pos(), 1, fmt.Sprintf("%s is a fixed path in %s, where any user can create it first: make it with mktemp", check.FirstField(p), strings.TrimSuffix(dir, "/")))
				return
			}
		}
	}
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Redirect:
			if c.Hdoc == nil {
				report(c.Word)
			}
			return false
		case *syntax.ParamExp:
			return false
		case *syntax.CallExpr:
			if name, _ := check.Command(c); name == "mktemp" {
				for _, a := range c.Assigns {
					report(a.Value)
				}
				return false
			}
		case *syntax.Word:
			report(c)
		}
		return true
	})
}
