package finalnewline

import (
	"bytes"

	"github.com/XavierChevalier/bashq/internal/check"
)

func init() {
	check.RegisterRule(check.Rule{
		Name:           "final-newline",
		Summary:        "a file does not end with a line feed",
		Kind:           check.Count,
		Severity:       "note",
		DefaultEnabled: true,
	})
	check.RegisterFileCheck(layoutFinalNewline)
}

// layoutFinalNewline reports a non-empty file whose last line has no line
// feed: tools that read line by line (wc -l, while read) miss it, and the
// next edit shows a change on a line nobody touched.
func layoutFinalNewline(in *check.Inspector) {
	if !in.On("final-newline") || len(in.Src) == 0 || bytes.HasSuffix(in.Src, []byte("\n")) {
		return
	}
	in.AddFile("final-newline", 1, "file does not end with a line feed: add one")
	if !bytes.HasSuffix(in.Src, []byte(`\`)) {
		in.Fix(check.Edit{Start: len(in.Src), End: len(in.Src), Text: "\n"})
	}
}
