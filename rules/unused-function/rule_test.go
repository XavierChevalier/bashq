package unusedfunction

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestUnusedFunction(t *testing.T) {
	_, got := checktest.ProjectFindings(t, "unused-function", map[string]string{
		"run.sh": "#!/bin/bash\nused() { :; }\nold() { :; }\nused\n",
	}, "")
	if got != "run.sh:3:old" {
		t.Errorf("findings = %q", got)
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"called from another file", map[string]string{
			"lib.sh": "helper() { :; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\nhelper\n",
		}, ""},
		{"library function nobody calls", map[string]string{
			"lib.sh": "helper() { :; }\nspare() { :; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\nhelper\n",
		}, "lib.sh:2:spare"},
		{"library sourced by nobody is an API", map[string]string{
			"lib.sh": "api_call() { :; }\n",
		}, ""},
		{"recursion alone is no use", map[string]string{
			"a.sh": "#!/bin/bash\nloop() {\n  loop\n}\n",
		}, "a.sh:2:loop"},
		{"callback passed as an argument", map[string]string{
			"a.sh": "#!/bin/bash\nping_host() { :; }\nold() { :; }\nwith_retry ping_host\n",
		}, "a.sh:3:old"},
		{"trap string, complete -F, export -f, xargs", map[string]string{
			"a.sh": "#!/bin/bash\ncleanup() { :; }\n_comp() { :; }\nwork() { :; }\nrun() { :; }\ntrap 'cleanup; echo done' EXIT\ncomplete -F _comp tool\nexport -f work\nfind . | xargs -n1 run\n",
		}, ""},
		{"dynamic call silences the file and its libraries", map[string]string{
			"lib.sh": "cmd_start() { :; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\ncmd_stop() { :; }\n\"cmd_$1\"\n",
		}, ""},
		{"eval of a variable is dynamic", map[string]string{
			"a.sh": "#!/bin/bash\nf() { :; }\neval \"$action\"\n",
		}, ""},
		{"main called at the bottom", map[string]string{
			"a.sh": "#!/bin/bash\nmain() { :; }\nmain \"$@\"\n",
		}, ""},
		{"bashx runs the cases and hooks of a test file", map[string]string{
			"calc.test.sh": "#!/bin/bash\nbefore_all() { :; }\nbefore_each() { :; }\nafter_each() { :; }\ntest_should_add() { :; }\nold() { :; }\n",
			"run.sh":       "#!/bin/bash\ntest_helper() { :; }\nafter_all() { :; }\n",
		}, "calc.test.sh:6:old run.sh:2:test_helper run.sh:3:after_all"},
		{"a name in a comment is no use", map[string]string{
			"a.sh": "#!/bin/bash\n# old() was replaced\nold() { :; }\n",
		}, "a.sh:3:old"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "unused-function", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := checktest.ProjectFindings(t, "unused-function", map[string]string{"a.sh": "#!/bin/bash\nold() { :; }\n"}, "")
	if f := fs[0]; f.Message != "old is never called, in any file: remove it" {
		t.Errorf("finding = %+v", f)
	}
}
