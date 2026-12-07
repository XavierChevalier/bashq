package variablenaming

import (
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "variable-naming",
		Summary:        "a local variable name does not follow the naming convention",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
		DefaultPattern: `^[a-z_][a-z0-9_]*$`,
	})
	check.RegisterFileCheck(conventionsVariableNaming)
}

// conventionsVariableNaming reports the variables a function declares
// (local, declare, typeset) whose name does not match the pattern.
func conventionsVariableNaming(in *check.Inspector) {
	if !in.On("variable-naming") {
		return
	}
	re := in.Pattern("variable-naming")
	for _, fn := range check.FuncDecls(in.Tree) {
		check.WalkBody(fn, false, func(n syntax.Node) bool {
			d, ok := n.(*syntax.DeclClause)
			if !ok {
				return true
			}
			flags := check.ConventionsDeclFlags(d)
			switch d.Variant.Value {
			case "local", "declare", "typeset":
				if strings.ContainsRune(flags, 'g') {
					return true // a global: constant-naming
				}
			default:
				return true // export, readonly, nameref
			}
			constant := in.Pattern("constant-naming")
			for _, a := range d.Args {
				if a.Name == nil || re.MatchString(a.Name.Value) || conventionsShellVariable(a.Name.Value) {
					continue
				}
				if strings.ContainsAny(flags, "rx") && constant.MatchString(a.Name.Value) {
					continue // local -r MAX=3, local -x NAME: a constant or an environment variable, named like one
				}
				in.Add("variable-naming", a.Name.Pos(), 1, fmt.Sprintf("variable name %s does not match %s", a.Name.Value, re))
			}
			return true
		})
	}
}

// conventionsShellVariables are the variables of the shell and of the
// environment that a function makes local to change its behaviour for a
// while (local IFS=, LC_ALL=C): their names are not the script's to choose.
var conventionsShellVariables = map[string]bool{}

func init() {
	for _, name := range strings.Fields(`IFS PATH CDPATH HOME PWD OLDPWD SHELL SHELLOPTS BASHOPTS
		OPTIND OPTARG OPTERR REPLY TMOUT TMPDIR TZ LANG LANGUAGE UMASK PS1 PS2 PS3 PS4
		FUNCNAME LINENO SECONDS RANDOM GLOBIGNORE TIMEFORMAT HISTFILE HISTSIZE HISTCONTROL
		COLUMNS LINES TERM EDITOR VISUAL PAGER USER LOGNAME MAILPATH`) {
		conventionsShellVariables[name] = true
	}
}

// conventionsShellVariable reports whether a name belongs to the shell or
// the environment: one of conventionsShellVariables, or LC_*, BASH_*.
func conventionsShellVariable(name string) bool {
	return conventionsShellVariables[name] || strings.HasPrefix(name, "LC_") || strings.HasPrefix(name, "BASH_")
}
