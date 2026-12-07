package todoformat

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTodoFormat(t *testing.T) {
	checktest.Cases(t, "todo-format", "", []checktest.Case{
		{"no owner", "# TODO: retry\necho hi\n", "1:(top level)"},
		{"owner", "# TODO(alice): retry\n# FIXME(bob): quote\necho hi\n", ""},
		{"every marker", "# FIXME quote it\n# XXX\n# HACK: x\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"trailing comment", "f() {\n  echo hi # TODO make it quiet\n}\n", "2:f"},
		{"marker in the middle", "# retry three times, TODO(alice): make it a flag\n# see TODO below\n", "2:(top level)"},
		{"no marker", "# TODOS and todo are fine\n", ""},
	})
	fs, _ := checktest.Findings(t, "todo-format", "# TODO: retry\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != `TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …)` {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.Findings(t, "todo-format", "# TODO(alice): x\n# TODO #12: y\n", "rules:\n  todo-format: {pattern: '^TODO #[0-9]+:'}\n"); got != "1:(top level)" {
		t.Errorf("custom pattern: %q", got)
	}
}
