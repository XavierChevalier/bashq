package redundantjump

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestRedundantJump(t *testing.T) {
	checktest.Cases(t, "redundant-jump", "", []checktest.Case{
		{"return at the end of a function", "f() {\n  echo hi\n  return\n}\n", "3:f"},
		{"return with a status", "f() {\n  echo hi\n  return 1\n}\n", ""},
		{"return earlier", "f() {\n  [[ -n $1 ]] || return\n  echo hi\n}\n", ""},
		{"return alone is an empty function", "f() { return; }\n", ""},
		{"return in a function a trap runs", "cleanup() {\n  rm -f \"$tmp\"\n  return\n}\ntrap cleanup EXIT\n", ""},
		{"return in a function a trap handler calls", "remove() {\n  rm -f \"$1\"\n  return\n}\non_exit() { remove \"$tmp\"; }\ntrap 'on_exit' EXIT\n", ""},
		{"return in a function no trap runs", "f() {\n  echo hi\n  return\n}\ntrap cleanup EXIT\nf\n", "3:f"},
		{"continue at the end of a loop", "for x in a b; do\n  echo \"$x\"\n  continue\ndone\n", "3:(top level)"},
		{"continue in a branch", "while read -r l; do\n  if [[ -z $l ]]; then continue; fi\n  echo \"$l\"\ndone\n", ""},
		{"continue to an outer loop", "for a in x; do\n  for b in y; do\n    echo\n    continue 2\n  done\ndone\n", ""},
	})
	fs, _ := checktest.Findings(t, "redundant-jump", "while a; do\n  b\n  continue\ndone\n", "")
	if f := fs[0]; f.Message != "continue at the end of a loop changes nothing: remove it" || f.Severity != "note" {
		t.Errorf("finding = %+v", f)
	}
}
