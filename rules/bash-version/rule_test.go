package bashversion

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestBashVersion(t *testing.T) {
	checktest.Cases(t, "bash-version", "", []checktest.Case{
		{"associative array", "declare -A colors=([red]=31)\n", "1:(top level)"},
		{"local -A in a function", "f() {\n  local -A seen\n}\n", "2:f"},
		{"indexed array is 2.0", "declare -a list\nlocal_list=(a b)\n", ""},
		{"case conversion", "echo \"${name,,}\" \"${name^^}\" \"${name^}\" \"${name,}\"\n", "1:(top level) 1:(top level) 1:(top level) 1:(top level)"},
		{"mapfile and readarray", "mapfile -t lines < f\nreadarray -t more < g\n", "1:(top level) 2:(top level)"},
		{"|& and &>>", "make |& tee log\nmake &>> log\n", "1:(top level) 2:(top level)"},
		{";& and ;;&", "case $x in\n  a) echo a ;&\n  b) echo b ;;&\n  *) : ;;\nesac\n", "2:(top level) 3:(top level)"},
		{"coproc", "coproc cat\n", "1:(top level)"},
		{"brace expansion with a step", "for i in {0..10..2}; do :; done\necho {1..3}\n", "1:(top level)"},
		{"globstar", "shopt -s globstar\n", "1:(top level)"},
		{"[[ -v ]]", "[[ -v name ]] && echo set\n", "1:(top level)"},
		{"negative slice length", "echo \"${s:1:-1}\"\necho \"${s:1:2}\"\n", "1:(top level)"},
		{"declare -g", "f() {\n  declare -g x=1\n}\n", "2:f"},
		{"negative index", "echo \"${a[-1]}\"\necho \"${a[1]}\"\n", "1:(top level)"},
		{"namerefs", "f() {\n  local -n ref=$1\n}\n", "2:f"},
		{"export -n is no nameref", "export -n PATH\n", ""},
		{"wait -n", "a &\nwait -n\n", "2:(top level)"},
		{"@ transformations", "echo \"${v@Q}\"\n", "1:(top level)"},
		{"bash 5 variables", "echo \"$EPOCHSECONDS\" \"${EPOCHREALTIME}\"\necho $SRANDOM\n", "1:(top level) 1:(top level) 2:(top level)"},
		{"in strings, not code", "echo 'declare -A and ${v,,}'\n", ""},
	})
	if _, got := checktest.Findings(t, "bash-version", "echo \"${v@Q}\" $EPOCHSECONDS $SRANDOM\nwait -n\n", "rules:\n  bash-version: {options: {target: \"5.0\"}}\n"); got != "1:(top level)" {
		t.Errorf("target 5.0: only SRANDOM (5.1) left, got %q", got)
	}
	if _, err := check.Resolve(checktest.Config(t, "rules:\n  bash-version: {options: {target: \"latest\"}}\n")); err == nil {
		t.Errorf("an unreadable target: want a configuration error")
	}
	fs, _ := checktest.Findings(t, "bash-version", "declare -A m\n", "")
	if f := fs[0]; f.Message != "declare -A (associative array) needs bash 4.0, newer than the 3.2 targeted: macOS still ships bash 3.2; raise rules.bash-version.options.target if you do not support it" {
		t.Errorf("message = %q", f.Message)
	}
	if _, got := checktest.Findings(t, "bash-version", "declare -A m\n", "rules:\n  bash-version: {options: {target: \"4.0\"}}\n"); got != "" {
		t.Errorf("target 4.0: %q", got)
	}
}
