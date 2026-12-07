package getoptsoptind

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestGetoptsOptind(t *testing.T) {
	loop := "  while getopts 'v' opt; do :; done\n"
	checktest.Cases(t, "getopts-optind", "", []checktest.Case{
		{"getopts without local OPTIND, called twice", "f() {\n  local opt\n" + loop + "}\nf -v\nf -v\n", "3:f"},
		{"never called in the file: called from elsewhere", "f() {\n  local opt\n" + loop + "}\n", "3:f"},
		{"local OPTIND", "f() {\n  local OPTIND opt\n" + loop + "}\nf -v\nf -v\n", ""},
		{"local OPTIND=1", "f() {\n  local OPTIND=1\n" + loop + "}\n", ""},
		{"local OPTIND OPTARG opt", "f() {\n  local OPTIND OPTARG opt\n" + loop + "}\n", ""},
		{"local -i OPTIND", "f() {\n  local -i OPTIND\n" + loop + "}\n", ""},
		{"declare OPTIND", "f() {\n  declare OPTIND\n" + loop + "}\n", ""},
		{"typeset OPTIND", "f() {\n  typeset OPTIND\n" + loop + "}\n", ""},
		{"OPTIND=1 before getopts", "f() {\n  OPTIND=1\n" + loop + "}\n", ""},
		{"OPTIND=1 after the loop", "f() {\n" + loop + "  shift $((OPTIND - 1))\n  OPTIND=1\n}\n", ""},
		{"(( OPTIND = 1 ))", "f() {\n  (( OPTIND = 1 ))\n" + loop + "}\n", ""},
		{"unset OPTIND", "f() {\n  unset OPTIND\n" + loop + "}\n", ""},
		{"shift $((OPTIND - 1)) only reads it", "f() {\n" + loop + "  shift $((OPTIND - 1))\n}\n", "2:f"},
		{"OPTIND=1 in a subshell resets nothing", "f() {\n  ( OPTIND=1 )\n" + loop + "}\n", "3:f"},
		{"once per function, on the first getopts", "f() {\n" + loop + "  getopts 'q' opt\n}\n", "2:f"},
		{"getopts on its own arguments", "f() {\n  local opt\n  getopts 'v' opt \"${args[@]}\"\n}\n", "3:f"},
		{"command getopts and builtin getopts", "f() {\n  command getopts 'v' opt\n}\ng() {\n  builtin getopts 'v' opt\n}\n", "2:f 5:g"},
		{"getopts at the top level runs once", "#!/bin/bash\nwhile getopts 'v' opt; do :; done\n", ""},
		{"function whose body is a subshell", "f() (\n" + loop + ")\nf -v\nf -v\n", ""},
		{"getopts in ( … )", "f() {\n  (\n  " + loop + "  )\n}\n", ""},
		{"getopts in $( … )", "f() {\n  local x\n  x=\"$(while getopts 'v' opt; do echo \"${opt}\"; done)\"\n}\n", ""},
		{"nested function checked on its own", "f() {\n  local OPTIND\n  g() {\n  " + loop + "  }\n  g -v\n  g -v\n}\n", "4:g"},
		{"local OPTIND of a nested function does not count", "f() {\n  g() { local OPTIND; getopts 'q' opt; }\n" + loop + "}\n", "3:f"},
		{"main called once from the top level of a script", "#!/bin/bash\nmain() {\n" + loop + "}\nmain \"$@\"\n", ""},
		{"called once behind a guard", "#!/bin/bash\nmain() {\n" + loop + "}\n[[ ${BASH_SOURCE[0]} != \"$0\" ]] || main \"$@\"\n", ""},
		{"called once from main, called once", "#!/bin/bash\nparse() {\n" + loop + "}\nmain() {\n  parse \"$@\"\n}\nmain \"$@\"\n", ""},
		{"called once from a function that declares local OPTIND", "parse() {\n" + loop + "}\ncmd() {\n  local OPTIND\n  parse \"$@\"\n  shift $((OPTIND - 1))\n}\n", ""},
		{"called once in a loop", "#!/bin/bash\nf() {\n" + loop + "}\nfor x in a b; do f -v \"$x\"; done\n", "3:f"},
		{"called once from a function called twice", "#!/bin/bash\nparse() {\n" + loop + "}\nmain() {\n  parse \"$@\"\n}\nmain -v\nmain -v\n", "3:parse"},
		{"called once, also named elsewhere", "#!/bin/bash\nf() {\n" + loop + "}\ntrap f EXIT\nf -v\n", "3:f"},
		{"called once after getopts at the top level", "#!/bin/bash\nwhile getopts 'v' opt; do :; done\nf() {\n  while getopts 'q' opt; do :; done\n}\nf -q\n", "4:f"},
		{"two functions called once, one after the other: the second starts where the first stopped", "#!/bin/bash\na() {\n" + loop + "}\nb() {\n" + loop + "}\na -v\nb -v\n", "3:a 6:b"},
		{"two functions called once from main, one after the other", "#!/bin/bash\na() {\n" + loop + "}\nb() {\n" + loop + "}\nmain() {\n  a -v\n  b -v\n}\nmain \"$@\"\n", "3:a 6:b"},
		{"subcommands called once from the branches of a case", "#!/bin/bash\ncmd_build() {\n" + loop + "}\ncmd_test() {\n" + loop + "}\ncase $1 in\n  build) shift; cmd_build \"$@\" ;;\n  test) shift; cmd_test \"$@\" ;;\nesac\n", ""},
		{"called once in a library: other files call it too", "f() {\n" + loop + "}\nf -v\n", "2:f"},
		{"dispatched once by \"cmd_$1\"", "#!/bin/bash\ncmd_build() {\n" + loop + "}\ncmd_test() {\n" + loop + "}\n\"cmd_$1\" \"${@:2}\"\n", ""},
		{"dispatched once by \"$@\"", "#!/bin/bash\nbuild() {\n" + loop + "}\n\"$@\"\n", ""},
		{"dispatched in a loop", "#!/bin/bash\ncmd_build() {\n" + loop + "}\nfor c in \"$@\"; do \"cmd_${c}\"; done\n", "3:cmd_build"},
		{"a dynamic call with another prefix calls something else", "#!/bin/bash\ncmd_build() {\n" + loop + "}\n\"do_$1\"\n", "3:cmd_build"},
		{"two dynamic calls", "#!/bin/bash\nbuild() {\n" + loop + "}\n$SUDO apt-get update\n\"$@\"\n", "3:build"},
		{"recursion is not one call", "#!/bin/bash\nf() {\n" + loop + "  f -v\n}\nf -v\n", "3:f"},
	})
	fs, got := checktest.Findings(t, "getopts-optind", "log() {\n  local opt\n  while getopts 'n' opt; do :; done\n}\n", "")
	if got != "3:log" {
		t.Fatalf("findings = %q", got)
	}
	if f := fs[0]; f.Col != 9 || f.Severity != "warning" || f.Message != "getopts in log without local OPTIND: the next call of log starts where this one stopped, and ignores its options; add local OPTIND at the top of log" {
		t.Errorf("finding = %+v", f)
	}
}
