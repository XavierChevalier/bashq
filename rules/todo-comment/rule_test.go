package todocomment

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTodoComment(t *testing.T) {
	// Off by default.
	if _, got := checktest.Findings(t, "todo-comment", "# TODO: retry\necho hi\n", ""); got != "1:(top level)" {
		t.Errorf("--rule runs it: %q", got)
	}
	checktest.Project(t, map[string]string{"a.sh": "# TODO: retry\necho hi\n"})
	r, _ := check.Run(check.Options{Config: checktest.Config(t, "shellcheck: {enabled: never}\n"), Paths: []string{"a.sh"}})
	for _, f := range r.New {
		if f.Rule == "todo-comment" {
			t.Errorf("off by default: %s at line %d", f.Rule, f.Line)
		}
	}
	checktest.Cases(t, "todo-comment", "", []checktest.Case{
		{"every marker", "# TODO a\n# FIXME b\n# XXX c\n# HACK d\necho hi\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level)"},
		{"trailing comment", "f() {\n  echo hi # FIXME: quote it\n}\n", "2:f"},
		{"in a word or a string", "# TODOS and todo are fine\necho 'TODO'\n", ""},
	})
	fs, _ := checktest.Findings(t, "todo-comment", "# FIXME: x\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "FIXME comment: finish the work, or track it in an issue" {
		t.Errorf("finding = %+v", f)
	}
}
