package indentation

import (
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "indentation",
		Summary:        "a line is not indented with the configured width",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
		Options:        map[string]string{"indent": "2"},
	})
	check.RegisterFileCheck(layoutIndentation)
}

// layoutIndentation reports, per function and for the code outside
// functions, the lines whose indentation is not made of the configured
// unit: spaces in a multiple of the width, or tabs only. Blank lines, data
// (heredoc bodies, multi-line strings) and continuation lines are skipped.
// One finding per function, on its first wrong line, with the count.
func layoutIndentation(in *check.Inspector) {
	if !in.On("indentation") {
		return
	}
	width, tabs, ok := check.LayoutIndentUnit(in.Option("indentation", "indent"))
	if !ok {
		return
	}
	unit := fmt.Sprintf("%d spaces", width)
	if tabs {
		unit = "tabs"
	}
	data := check.LayoutDataLines(in)
	type bad struct{ first, count int }
	byFunc := map[string]*bad{}
	var order []string
	for i, line := range in.Lines {
		n := i + 1
		if strings.TrimSpace(line) == "" || data.StartIn[n] || (i > 0 && layoutContinues(in.Lines[i-1])) {
			continue
		}
		lead := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		wrong := strings.Contains(lead, " ")
		if !tabs {
			wrong = strings.Contains(lead, "\t") || len(lead)%width != 0
		}
		if !wrong {
			continue
		}
		fn := in.File.FunctionAt(n).Name
		if b, seen := byFunc[fn]; seen {
			b.count++
			continue
		}
		byFunc[fn] = &bad{first: n, count: 1}
		order = append(order, fn)
	}
	for _, fn := range order {
		b := byFunc[fn]
		msg := fmt.Sprintf("%d line is not indented with %s", b.count, unit)
		if b.count > 1 {
			msg = fmt.Sprintf("%d lines are not indented with %s", b.count, unit)
		}
		in.AddAt("indentation", b.first, 1, b.count, msg)
	}
}

// layoutContinues reports whether a line goes on on the next one: it ends
// with \, |, && or ||. The next line is then aligned, not indented.
func layoutContinues(line string) bool {
	t := strings.TrimRight(line, " \t\r")
	return strings.HasSuffix(t, "\\") || strings.HasSuffix(t, "|") || strings.HasSuffix(t, "&&")
}
