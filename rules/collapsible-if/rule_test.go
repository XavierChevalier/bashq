package collapsibleif

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestCollapsibleIf(t *testing.T) {
	checktest.Cases(t, "collapsible-if", "", []checktest.Case{
		{"if holding only an if", "if a; then\n  if b; then\n    c\n  fi\nfi\n", "1:(top level)"},
		{"in a function, on one line", "f() {\n  if a; then if b; then c; fi; fi\n}\n", "2:f"},
		{"outer else", "if a; then if b; then c; fi; else d; fi\n", ""},
		{"inner else", "if a; then if b; then c; else d; fi; fi\n", ""},
		{"inner elif", "if a; then if b; then c; elif d; then e; fi; fi\n", ""},
		{"more in the body", "if a; then\n  x\n  if b; then c; fi\nfi\n", ""},
		{"elif holding an if is not collapsible", "if a; then b; elif c; then if d; then e; fi; fi\n", ""},
		{"redirected inner if", "if a; then if b; then c; fi >log; fi\n", ""},
	})
}
