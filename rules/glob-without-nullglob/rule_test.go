package globwithoutnullglob

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestGlobWithoutNullglob(t *testing.T) {
	checktest.Cases(t, "glob-without-nullglob", "", []checktest.Case{
		{"loop over a glob", "for f in *.log; do\n  gzip \"$f\"\ndone\n", "1:(top level)"},
		{"in a function, a path glob", "f() {\n  for d in \"$root\"/*/; do echo \"$d\"; done\n}\n", "2:f"},
		{"nullglob set", "shopt -s nullglob\nfor f in *.log; do gzip \"$f\"; done\n", ""},
		{"failglob set with another option", "shopt -s extglob failglob\nfor f in *.log; do gzip \"$f\"; done\n", ""},
		{"nullglob unset is not set", "shopt -u nullglob\nfor f in *.log; do gzip \"$f\"; done\n", "2:(top level)"},
		{"existence check first", "for f in *.log; do\n  [[ -e $f ]] || continue\n  gzip \"$f\"\ndone\n", ""},
		{"if -f first", "for f in *.log; do\n  if [ -f \"$f\" ]; then gzip \"$f\"; fi\ndone\n", ""},
		{"check of another variable", "for f in *.log; do\n  [[ -e $g ]] || continue\ndone\n", "1:(top level)"},
		{"quoted pattern is a word", "for f in \"*.log\" a b; do :; done\n", ""},
		{"no glob", "for f in a b \"$@\"; do :; done\n", ""},
	})
}
