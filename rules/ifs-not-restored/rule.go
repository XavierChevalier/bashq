package ifsnotrestored

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "ifs-not-restored",
		Summary:        "IFS is changed for the whole script",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(logicIFSNotRestored)
}

// logicIFSNotRestored reports IFS changed for the rest of a script or of
// a function's callers: at the top level, or in a function without local
// IFS, with no restore after it in the same scope (IFS=$old, unset IFS,
// IFS=$' \t\n'). Every later unquoted expansion and read splits on the
// new IFS. Not reported: a prefix assignment (IFS=, read …), which lasts
// one command; a subshell; and the strict-mode IFS=$'\n\t' at the top
// level, set for the whole script on purpose.
func logicIFSNotRestored(in *check.Inspector) {
	if !in.On("ifs-not-restored") {
		return
	}
	report := func(assigns []*syntax.Assign, restores []syntax.Pos, topLevel bool) {
		for _, a := range assigns {
			if topLevel && logicIsStrictIFS(a.Value) {
				continue
			}
			restored := false
			for _, r := range restores {
				if r.Offset() > a.Pos().Offset() {
					restored = true
				}
			}
			if !restored {
				in.Add("ifs-not-restored", a.Pos(), 1, "IFS is changed for everything that follows: use local IFS, a prefix (IFS=, read …), or restore it")
			}
		}
	}
	collect := func(root syntax.Node) (assigns []*syntax.Assign, restores []syntax.Pos, local bool) {
		syntax.Walk(root, func(n syntax.Node) bool {
			switch c := n.(type) {
			case *syntax.FuncDecl:
				return false // a scope of its own
			case *syntax.Subshell, *syntax.CmdSubst, *syntax.ProcSubst:
				return false
			case *syntax.DeclClause:
				for _, a := range c.Args {
					if a.Name != nil && a.Name.Value == "IFS" && c.Variant.Value != "export" {
						local = true
					}
				}
				return false
			case *syntax.CallExpr:
				if len(c.Args) > 0 {
					if name, _ := check.Static(c.Args[0]); name == "unset" {
						for _, w := range c.Args[1:] {
							if v, _ := check.Static(w); v == "IFS" {
								restores = append(restores, c.Pos())
							}
						}
					}
					return true // prefix assignments last one command
				}
				for _, a := range c.Assigns {
					if a.Name == nil || a.Name.Value != "IFS" {
						continue
					}
					if logicIsRestoreIFS(a.Value) {
						restores = append(restores, a.Pos())
					} else {
						assigns = append(assigns, a)
					}
				}
			}
			return true
		})
		return assigns, restores, local
	}
	assigns, restores, _ := collect(in.Tree)
	report(assigns, restores, true)
	for _, fn := range check.FuncDecls(in.Tree) {
		assigns, restores, local := collect(fn.Body)
		if !local {
			report(assigns, restores, false)
		}
	}
}

// logicIsRestoreIFS reports whether a value puts back an IFS: a variable
// ($old_ifs, "$OIFS") or the default, $' \t\n'.
func logicIsRestoreIFS(w *syntax.Word) bool {
	if w == nil {
		return false
	}
	if check.LogicPlainExpansionOf(w) != "" {
		return true
	}
	return logicAnsiValue(w) == " \\t\\n"
}

// logicIsStrictIFS reports whether a value is the strict mode's $'\n\t'.
func logicIsStrictIFS(w *syntax.Word) bool {
	return w != nil && logicAnsiValue(w) == "\\n\\t"
}

// logicAnsiValue returns the raw text of a word that is one $'…' string.
func logicAnsiValue(w *syntax.Word) string {
	if len(w.Parts) != 1 {
		return ""
	}
	if q, ok := w.Parts[0].(*syntax.SglQuoted); ok && q.Dollar {
		return q.Value
	}
	return ""
}
