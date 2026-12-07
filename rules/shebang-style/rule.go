package shebangstyle

import (
	"fmt"
	"sort"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "shebang-style",
		Summary:        "the scripts of a project mix shebangs",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterProjectCheck(conventionsShebangStyle)
}

// conventionsShebangStyle reports the scripts that invoke their shell
// differently from most scripts of the project running the same shell:
// #!/bin/bash among #!/usr/bin/env bash. Options (#!/bin/bash -e) do not
// count, and sh and bash are different shells, compared apart. On a tie,
// the style of the first script, in path order, wins.
func conventionsShebangStyle(p *check.Workspace) {
	if !p.On("shebang-style") {
		return
	}
	type script struct {
		file         *check.ProjectFile
		shell, style string
	}
	var scripts []script
	count := map[string]map[string]int{}
	first := map[string]string{}
	for _, f := range p.Files {
		firstLine, _, _ := strings.Cut(string(f.Src), "\n")
		shell, style := check.ConventionsShebang(strings.TrimSuffix(firstLine, "\r"))
		if shell == "" {
			continue
		}
		scripts = append(scripts, script{f, shell, style})
		if count[shell] == nil {
			count[shell] = map[string]int{}
			first[shell] = style
		}
		count[shell][style]++
	}
	majority := map[string]string{}
	total := map[string]int{}
	for shell, styles := range count {
		names := make([]string, 0, len(styles))
		for style, n := range styles {
			names = append(names, style)
			total[shell] += n
		}
		sort.Strings(names)
		best := first[shell]
		for _, style := range names {
			if styles[style] > styles[best] {
				best = style
			}
		}
		majority[shell] = best
	}
	for _, s := range scripts {
		want := majority[s.shell]
		if s.style == want {
			continue
		}
		p.AddFile(s.file, "shebang-style", 1, fmt.Sprintf("#!%s runs %s, the other %s scripts use #!%s (%d of %d): use one", s.style, s.shell, s.shell, want, count[s.shell][want], total[s.shell]))
	}
}
