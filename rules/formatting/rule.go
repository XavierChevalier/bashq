package formatting

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/XavierChevalier/bashq/internal/check"

	"mvdan.cc/sh/v3/syntax"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "formatting",
		Summary:        "the code is not formatted like shfmt formats it",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
		Options:        map[string]string{"indent": "2"},
	})
	check.RegisterFileCheck(layoutFormatting)
}

// layoutFormatting prints the syntax tree the way shfmt does, with the
// configured indent, and reports a file whose text differs: once, on the
// first line that differs, with the size of the differing range (from the
// first to the last differing line, after the common start and end).
func layoutFormatting(in *check.Inspector) {
	if !in.On("formatting") {
		return
	}
	value := in.Option("formatting", "indent")
	width, _, ok := check.LayoutIndentUnit(value)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := syntax.NewPrinter(syntax.Indent(uint(width))).Print(&buf, in.Tree); err != nil {
		return
	}
	if len(in.Src) == 0 {
		return // nothing to format; the printer writes a lone line feed
	}
	got, want := in.Lines, check.Lines(buf.Bytes())
	start := 0
	for start < len(got) && start < len(want) && strings.TrimSuffix(got[start], "\r") == want[start] {
		start++
	}
	if start == len(got) && start == len(want) {
		return
	}
	end := 0
	for end < len(got)-start && end < len(want)-start &&
		strings.TrimSuffix(got[len(got)-1-end], "\r") == want[len(want)-1-end] {
		end++
	}
	differ := max(len(got)-start-end, len(want)-start-end)
	shfmt := "shfmt -w"
	if width > 0 {
		shfmt = fmt.Sprintf("shfmt -i %d -w", width)
	}
	noun := "lines differ"
	if differ == 1 {
		noun = "line differs"
	}
	in.AddAt("formatting", min(start+1, max(len(got), 1)), 0, differ,
		fmt.Sprintf("file is not formatted like shfmt formats it (%d %s from here): run %s %s", differ, noun, shfmt, in.File.Path))
}
