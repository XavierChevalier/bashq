package missingusage

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "missing-usage",
		Summary:        "a script takes arguments and has no usage",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityMissingUsage)
}

// reliabilityMissingUsage reports a script (a file with a shebang) that
// takes arguments, at its top level or in its main function ($1, $#,
// shift, getopts), and says nowhere how to call it: no usage, no -h or
// --help.
func reliabilityMissingUsage(in *check.Inspector) {
	if !in.On("missing-usage") || len(in.Lines) == 0 || !strings.HasPrefix(in.Lines[0], "#!") {
		return
	}
	takes, help := false, false
	// getopts 'vh' handles -h. A wrapper that hands "$@" to exec leaves
	// the usage to the program it runs.
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		if c, ok := n.(*syntax.CallExpr); ok && len(c.Args) > 1 {
			switch name, _ := check.Static(c.Args[0]); name {
			case "getopts":
				if spec, _ := check.Static(c.Args[1]); strings.Contains(spec, "h") {
					help = true
				}
			case "exec":
				for _, w := range c.Args[1:] {
					if strings.Contains(string(in.Src[w.Pos().Offset():w.End().Offset()]), "$@") {
						help = true
					}
				}
			}
		}
		return !help
	})
	visit := func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.FuncDecl:
			return false
		case *syntax.ParamExp:
			if c.Param != nil {
				if k, err := strconv.Atoi(c.Param.Value); (err == nil && k > 0) || c.Param.Value == "#" {
					takes = true
				}
			}
		case *syntax.CallExpr:
			if name, _ := check.Static(check.ReliabilityFirst(c)); name == "getopts" || name == "shift" {
				takes = true
			}
		}
		return !takes
	}
	for _, s := range in.Tree.Stmts {
		syntax.Walk(s, visit)
	}
	for _, fn := range check.FuncDecls(in.Tree) {
		if fn.Name != nil && fn.Name.Value == "main" {
			check.WalkBody(fn, false, visit)
		}
	}
	if !takes || help || reliabilityUsage.Match(in.Src) {
		return
	}
	in.AddFile("missing-usage", 1, "script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments")
}

// reliabilityUsage matches a usage message or help option.
var reliabilityUsage = regexp.MustCompile(`(?i)usage|--help|(^|[\s'"(|])-h([\s'")|]|$)`)
