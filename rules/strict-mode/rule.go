package strictmode

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "strict-mode",
		Summary:        "a script does not set -euo pipefail",
		Kind:           check.Count,
		Severity:       "warning",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(strictMode)
}

// strictMode reports a script that does not stop on errors: errexit
// (set -e), nounset (set -u) and, in bash, ksh and zsh, pipefail. A script
// is a file with a shebang; a library, sourced by scripts, has none and
// inherits their options. The options count when the shebang passes them
// (#!/bin/bash -eu) or when a top-level set turns them on.
func strictMode(in *check.Inspector) {
	if !in.On("strict-mode") {
		return
	}
	all := in.Lines
	if len(all) == 0 || !strings.HasPrefix(all[0], "#!") {
		return
	}
	shebang := strings.Fields(strings.TrimPrefix(all[0], "#!"))
	want := []string{"errexit", "nounset"}
	for _, f := range shebang {
		switch strings.TrimSuffix(f[strings.LastIndex(f, "/")+1:], "\r") {
		case "bash", "ksh", "zsh", "mksh":
			want = append(want, "pipefail")
		}
	}
	on := map[string]bool{}
	check.SetOptions(shebang, on)
	for _, s := range in.Tree.Stmts {
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Args) == 0 {
			continue
		}
		if name, _ := check.Static(c.Args[0]); name != "set" {
			continue
		}
		var args []string
		for _, w := range c.Args[1:] {
			v, _ := check.Static(w)
			args = append(args, v)
		}
		check.SetOptions(args, on)
	}
	var missing []string
	for _, opt := range want {
		if !on[opt] {
			missing = append(missing, opt)
		}
	}
	if len(missing) == 0 {
		return
	}
	fix := "set -eu"
	if len(want) == 3 {
		fix = "set -euo pipefail"
	}
	in.AddFile("strict-mode", 1, fmt.Sprintf("script does not set %s: an error does not stop it; start it with %s", strings.Join(missing, ", "), fix))
}
