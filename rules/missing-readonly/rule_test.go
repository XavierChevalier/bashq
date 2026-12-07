package missingreadonly

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestMissingReadonly(t *testing.T) {
	checktest.Cases(t, "missing-readonly", "", []checktest.Case{
		{"assigned once", "#!/bin/bash\nRELEASES=/srv/app\necho \"$RELEASES\"\n", "2:(top level)"},
		{"quoted value", "#!/bin/bash\nNAME='my app'\nURL=\"https://x\"\n", "2:(top level) 3:(top level)"},
		{"already readonly", "#!/bin/bash\nreadonly RELEASES=/srv/app\nA=1\nreadonly A\n", ""},
		{"reassigned", "#!/bin/bash\nVERBOSE=false\nVERBOSE=true\n", ""},
		{"changed in a function", "#!/bin/bash\nCOUNT=0\nf() { COUNT=1; }\n", ""},
		{"changed by read, for, arithmetic, unset", "#!/bin/bash\nA=1\nB=1\nC=0\nD=1\nread -r A\nfor B in x; do :; done\n(( C++ ))\nunset D\n", ""},
		{"used as a prefix", "#!/bin/bash\nLANG=C\nLANG=fr sort f\n", ""},
		{"exported", "#!/bin/bash\nAPP=/srv\nexport APP\n", ""},
		{"local of the same name elsewhere", "#!/bin/bash\nN=3\nf() { local N=1; }\n", ""},
		{"value with an expansion", "#!/bin/bash\nDIR=$(pwd)\nLOG=\"$HOME/log\"\n", ""},
		{"append and arrays", "#!/bin/bash\nA+=x\nB=(1 2)\nC[0]=1\n", ""},
		{"inside a block", "#!/bin/bash\nif x; then\n  MODE=fast\nfi\n", ""},
		{"a library may be sourced twice", "RELEASES=/srv/app\n", ""},
		{"prefix of a command is no global", "#!/bin/bash\nTZ=UTC date\n", ""},
		{"default assignment", "#!/bin/sh\nMODE=fast\n: \"${MODE:=slow}\"\nLEVEL=1\necho ${LEVEL=2}\n", ""},
		{"printf -v and getopts", "#!/bin/bash\nOUT=x\nOPT=y\nprintf -v OUT '%s' z\ngetopts ab OPT\n", ""},
	})
	fs, _ := checktest.Findings(t, "missing-readonly", "#!/bin/bash\nRELEASES=/srv/app\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "RELEASES is assigned once and never changed: declare it readonly" {
		t.Errorf("finding = %+v", f)
	}
}
