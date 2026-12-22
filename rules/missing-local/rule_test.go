package missinglocal

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestMissingLocal(t *testing.T) {
	checktest.Cases(t, "missing-local", "", []checktest.Case{
		{"plain assignment", "f() {\n  count=0\n}\n", "2:f"},
		{"declared local", "f() {\n  local count\n  count=0\n}\n", ""},
		{"declared after: still declared", "f() {\n  count=0\n  local count\n}\n", ""},
		{"local with a value", "f() {\n  local count=0\n  count=1\n}\n", ""},
		{"declare and typeset are local", "f() {\n  declare a=1\n  typeset b=2\n  a=3 b=4\n}\n", ""},
		{"declare -g is global on purpose", "f() {\n  declare -g seen=1\n  seen=2\n}\n", ""},
		{"export and readonly are global on purpose", "f() {\n  export path_x=1\n  readonly mode=2\n}\n", ""},
		{"uppercase is a global by convention", "f() {\n  RESULT=1\n  IFS=,\n}\n", ""},
		{"prefix assignment lasts one command", "f() {\n  IFS=, read_it\n  lang=C sort\n}\n", ""},
		{"for loop variable", "f() {\n  for host in a b; do :; done\n}\n", "2:f"},
		{"select variable", "f() {\n  select opt in a b; do :; done\n}\n", "2:f"},
		{"read variables", "f() {\n  read -r first rest\n}\n", "2:f 2:f"},
		{"read options with values", "f() {\n  read -r -p 'name? ' -t 5 answer\n}\n", "2:f"},
		{"read -a array", "f() {\n  read -ra parts\n}\n", "2:f"},
		{"read without a name sets REPLY", "f() {\n  read -r\n}\n", ""},
		{"mapfile", "f() {\n  mapfile -t lines < file\n}\n", "2:f"},
		{"readarray with a delimiter", "f() {\n  readarray -d , -t fields\n}\n", "2:f"},
		{"printf -v", "f() {\n  printf -v out '%s' x\n}\n", "2:f"},
		{"getopts", "f() {\n  while getopts 'ab:' opt; do :; done\n}\n", "2:f"},
		{"arithmetic assignment", "f() {\n  (( total += 2 ))\n}\n", "2:f"},
		{"arithmetic increment", "f() {\n  (( i++ ))\n}\n", "2:f"},
		{"c-style for", "f() {\n  for ((i = 0; i < 3; i++)); do :; done\n}\n", "2:f"},
		{"let", "f() {\n  let n=1\n}\n", "2:f"},
		{"arithmetic expansion", "f() {\n  echo $(( n = 1 ))\n}\n", "2:f"},
		{"comparison is no assignment", "f() {\n  local n=1\n  (( n > 0 && m == 2 ))\n}\n", ""},
		{"array element", "f() {\n  arr[0]=1\n}\n", "2:f"},
		{"append", "f() {\n  list+=(x)\n}\n", "2:f"},
		{"reported once per name", "f() {\n  n=1\n  n=2\n}\n", "2:f"},
		{"subshell: nothing leaks", "f() {\n  ( n=1 )\n  x=$(y=2; echo $y)\n}\n", "3:f"},
		{"nested function is its own scope", "f() {\n  local a=1\n  g() {\n    a=2\n  }\n}\n", "4:g"},
		{"a nested function sets a local of its caller", "f() {\n  local a=1\n  g() {\n    a=2\n    b=2\n  }\n  g\n}\n", "5:g"},
		{"called elsewhere too", "f() {\n  local a=1\n  g() {\n    a=2\n  }\n  g\n}\nf\ng\n", "4:g"},
		{"two functions each with theirs", "f() {\n  local a\n  g() { a=2; }\n  g\n}\nh() {\n  local a\n  g() { a=2; }\n  capture g\n}\n", ""},
		{"not local around it", "f() {\n  declare -g a=1\n  export b=1\n  g() {\n    a=2 b=2\n  }\n  g\n}\n", "5:g 5:g"},
		{"a function beside it", "f() { local a; }\ng() {\n  a=2\n}\n", "3:g"},
		{"outer assignment, inner local", "f() {\n  b=1\n  g() { local b=2; }\n}\n", "2:f"},
		{"top level is global anyway", "n=1\nfor x in a; do :; done\n", ""},
		{"mixed case is reported", "f() {\n  myVar=1\n}\n", "2:f"},
	})
	fs, _ := checktest.Findings(t, "missing-local", "f() {\n  count=0\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Message != "count is assigned without local: it leaks out of f" || f.Severity != "warning" {
		t.Errorf("finding = %+v", f)
	}
}
