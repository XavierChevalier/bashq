package identicalfunctions

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "identical-functions",
		Summary:        "two functions have the same body",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(deadcodeIdenticalFunctions)
}

// deadcodeMinCommands is the smallest body identical-functions compares:
// two one-line wrappers alike are no copy worth a library.
const deadcodeMinCommands = 3

// deadcodeIdenticalFunctions reports a function whose body is the same as
// an earlier one's, printed canonically (formatting does not matter;
// quoting and comments do), in any file of the project. Bodies under three
// commands are not compared.
func deadcodeIdenticalFunctions(p *check.Workspace) {
	if !p.On("identical-functions") {
		return
	}
	type first struct {
		file *check.ProjectFile
		decl *syntax.FuncDecl
	}
	seen := map[string]first{}
	printer := syntax.NewPrinter()
	for _, f := range p.Files {
		for _, fn := range check.FuncDecls(f.Tree) {
			if fn.Name == nil || deadcodeCommands(fn.Body) < deadcodeMinCommands {
				continue
			}
			// One statement per line: { a; b; } and a block over two
			// lines are the same body.
			var b strings.Builder
			if _, sub := fn.Body.Cmd.(*syntax.Subshell); sub {
				b.WriteString("( subshell )\n")
			}
			for _, s := range check.DeadcodeBody(fn) {
				if err := printer.Print(&b, s); err != nil {
					continue
				}
				b.WriteString("\n")
			}
			key := b.String()
			if prev, ok := seen[key]; ok {
				if prev.file == f && prev.decl.Name.Value == fn.Name.Value {
					continue // a redefinition: duplicate-function reports it
				}
				p.Add(f, "identical-functions", int(fn.Pos().Line()), int(fn.Pos().Col()), 1,
					fmt.Sprintf("%s has the same body as %s at %s:%d: keep one, in a library both source", fn.Name.Value, prev.decl.Name.Value, prev.file.File.Path, prev.decl.Pos().Line()))
				continue
			}
			seen[key] = first{f, fn}
		}
	}
}

// deadcodeCommands counts the statements of a node, nested ones included.
func deadcodeCommands(n syntax.Node) int {
	count := 0
	syntax.Walk(n, func(n syntax.Node) bool {
		if s, ok := n.(*syntax.Stmt); ok {
			if _, block := s.Cmd.(*syntax.Block); !block {
				count++
			}
		}
		return true
	})
	return count
}
