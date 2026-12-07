package missingusage

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestMissingUsage(t *testing.T) {
	checktest.Cases(t, "missing-usage", "", []checktest.Case{
		{"reads $1 at the top level", "#!/bin/bash\nhost=$1\nssh \"$host\" uptime\n", "1:"},
		{"a usage function", "#!/bin/bash\nusage() { echo \"usage: x <host>\" >&2; }\n[[ $# -eq 1 ]] || { usage; exit 2; }\n", ""},
		{"a usage string", "#!/bin/bash\n(( $# )) || { echo 'Usage: x <host>' >&2; exit 2; }\n", ""},
		{"--help handled", "#!/bin/bash\ncase $1 in --help) man x ;; esac\n", ""},
		{"getopts handles -h", "#!/bin/bash\nwhile getopts 'vh' o; do\n  case $o in\n    h) show_doc ;;\n  esac\ndone\n", ""},
		{"-h pattern", "#!/bin/bash\ncase \"$1\" in -h) show_doc ;; esac\n", ""},
		{"getopts", "#!/bin/bash\nwhile getopts 'v' o; do :; done\n", "1:"},
		{"main reads its arguments", "#!/bin/bash\nmain() {\n  local host=$1\n}\nmain \"$@\"\n", "1:"},
		{"passes $@ through only", "#!/bin/bash\nexec /opt/app/bin/app \"$@\"\n", ""},
		{"a wrapper that looks at $# then execs", "#!/bin/sh\nif test $# = 0; then trigger; exit 0; fi\nexec /sbin/real \"$@\"\n", ""},
		{"function arguments do not count", "#!/bin/bash\nf() { echo \"$1\"; }\nf x\n", ""},
		{"a library is no script", "f() { :; }\nx=$1\n", ""},
	})
	fs, _ := checktest.Findings(t, "missing-usage", "#!/bin/bash\nx=$1\n", "")
	if f := fs[0]; f.Function != "" || f.Message != "script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments" {
		t.Errorf("finding = %+v", f)
	}
}
