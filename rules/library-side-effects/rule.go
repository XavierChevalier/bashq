package librarysideeffects

import (
	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "library-side-effects",
		Summary:        "a library runs code, sets options or changes directory when sourced",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(reliabilityLibrarySideEffects)
}

// reliabilityLibrarySideEffects reports the statements a library runs at
// its top level, when a script sources it.
func reliabilityLibrarySideEffects(in *check.Inspector) {
	if !in.On("library-side-effects") || !check.ReliabilityLibrary(in) {
		return
	}
	for _, s := range in.Tree.Stmts {
		name := reliabilityOffender(s)
		if name == "" {
			continue
		}
		effect, ok := reliabilityEffects[name]
		if !ok {
			in.Add("library-side-effects", s.Pos(), 1, name+" runs when a script sources this library: a library should only define functions and constants; move it into a function")
			continue
		}
		in.Add("library-side-effects", s.Pos(), 1, name+" runs when a script sources this library: it "+effect+" of every script that does; a library should only define functions and constants")
	}
}

// reliabilityEffects say what the commands that change the shell do to
// the script that sources a library.
var reliabilityEffects = map[string]string{
	"set":   "changes the shell options",
	"shopt": "changes the shell options",
	"cd":    "changes the directory",
	"trap":  "replaces the traps",
	"exit":  "ends the run",
	"umask": "changes the file mode mask",
}

// reliabilityLibraryOK are the commands a library may run at its top level:
// load other libraries, set defaults (: "${X:=1}"), leave early (an include
// guard's return).
var reliabilityLibraryOK = map[string]bool{"source": true, ".": true, ":": true, "return": true, "true": true}

// reliabilityOffender returns the command a top-level statement of a
// library runs, "" when it only defines: functions, assignments,
// declarations, tests, and the include guard.
func reliabilityOffender(s *syntax.Stmt) string {
	switch c := s.Cmd.(type) {
	case *syntax.FuncDecl, *syntax.DeclClause, *syntax.TestClause, *syntax.ArithmCmd, nil:
		return ""
	case *syntax.CallExpr:
		if len(c.Args) == 0 {
			return ""
		}
		name, ok := check.Static(c.Args[0])
		if !ok {
			return "a command"
		}
		if reliabilityLibraryOK[name] || name == "[" || name == "test" {
			return ""
		}
		return name
	case *syntax.BinaryCmd:
		if c.Op == syntax.AndStmt || c.Op == syntax.OrStmt {
			// Name the command whose effect on the script is known, the
			// exit of command -v jq || exit 0, before a plain command.
			x, y := reliabilityOffender(c.X), reliabilityOffender(c.Y)
			if _, known := reliabilityEffects[x]; x == "" || !known && reliabilityEffects[y] != "" {
				return y
			}
			return x
		}
	case *syntax.IfClause:
		for e := c; e != nil; e = e.Else {
			for _, list := range [][]*syntax.Stmt{e.Cond, e.Then} {
				for _, st := range list {
					if name := reliabilityOffender(st); name != "" {
						return name
					}
				}
			}
		}
		return ""
	case *syntax.Block:
		for _, st := range c.Stmts {
			if name := reliabilityOffender(st); name != "" {
				return name
			}
		}
		return ""
	}
	return "code"
}
