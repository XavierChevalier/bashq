package npminstallscripts

import (
	"fmt"
	"slices"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "npm-install-scripts",
		Summary:        "npm install runs the install scripts of every dependency",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(npmInstallScriptsCheck)
}

// npmInstallScriptsCommands are, per JavaScript package manager, the
// subcommands that install and run the install scripts of dependencies.
// A bare yarn installs too. pnpm is not there: since version 10 it runs
// only the scripts of the dependencies listed in onlyBuiltDependencies.
var npmInstallScriptsCommands = map[string][]string{
	"npm":  {"install", "i", "ci", "add", "install-test", "it"},
	"yarn": {"install", "add", ""},
}

// npmInstallScriptsCheck reports npm and yarn installs without
// --ignore-scripts: every dependency, and its dependencies, can run code
// on the machine at install time (preinstall, postinstall). A file that
// turns the scripts off for good (npm_config_ignore_scripts=true, npm
// config set ignore-scripts true) is not reported.
func npmInstallScriptsCheck(in *check.Inspector) {
	if !in.On("npm-install-scripts") {
		return
	}
	var installs []*syntax.CallExpr
	ignored := false
	syntax.Walk(in.Tree, func(n syntax.Node) bool {
		switch c := n.(type) {
		case *syntax.Assign:
			if c.Name != nil && strings.EqualFold(c.Name.Value, "npm_config_ignore_scripts") {
				if v, _ := check.Static(c.Value); v == "true" || v == "1" {
					ignored = true
				}
			}
		case *syntax.CallExpr:
			name, args := check.Command(c)
			subs, ok := npmInstallScriptsCommands[name]
			if !ok {
				return true
			}
			var words []string
			for _, w := range args {
				v, _ := check.Static(w)
				words = append(words, v)
			}
			if name == "npm" && len(words) >= 4 && words[0] == "config" && words[1] == "set" && words[2] == "ignore-scripts" && words[3] == "true" {
				ignored = true
				return true
			}
			sub := ""
			for _, v := range words {
				if !strings.HasPrefix(v, "-") {
					sub = v
					break
				}
			}
			if !slices.Contains(subs, sub) {
				return true
			}
			for _, v := range words {
				if v == "--ignore-scripts" || v == "--ignore-scripts=true" {
					return true
				}
			}
			installs = append(installs, c)
		}
		return true
	})
	if ignored {
		return
	}
	for _, c := range installs {
		name, _ := check.Command(c)
		in.Add("npm-install-scripts", c.Pos(), 1, fmt.Sprintf("%s install runs the install scripts of every dependency: add --ignore-scripts, and run the ones you need yourself", name))
	}
}
