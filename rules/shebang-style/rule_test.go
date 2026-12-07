package shebangstyle

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestShebangStyle(t *testing.T) {
	_, got := checktest.ProjectFindings(t, "shebang-style", map[string]string{
		"a.sh": "#!/usr/bin/env bash\necho a\n",
		"b.sh": "#!/usr/bin/env bash\necho b\n",
		"c.sh": "#!/bin/bash\necho c\n",
	}, "")
	if got != "c.sh:1:" {
		t.Errorf("findings = %q", got)
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"options do not count", map[string]string{"a.sh": "#!/bin/bash -e\n", "b.sh": "#!/bin/bash\n"}, ""},
		{"sh and bash apart", map[string]string{"a.sh": "#!/bin/sh\n", "b.sh": "#!/usr/bin/env bash\n", "c.sh": "#!/usr/bin/env bash\n"}, ""},
		{"env -S", map[string]string{"a.sh": "#!/usr/bin/env -S bash -eu\n", "b.sh": "#!/usr/bin/env bash\n", "c.sh": "#!/bin/bash\n"}, "c.sh:1:"},
		{"tie: the first script wins", map[string]string{"a.sh": "#!/bin/bash\n", "b.sh": "#!/usr/bin/env bash\n"}, "b.sh:1:"},
		{"libraries have none", map[string]string{"a.sh": "#!/bin/bash\n", "lib.sh": "f() { :; }\n"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "shebang-style", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := checktest.ProjectFindings(t, "shebang-style", map[string]string{"a.sh": "#!/usr/bin/env bash\n", "b.sh": "#!/usr/bin/env bash\n", "c.sh": "#!/bin/bash\n"}, "")
	if f := fs[0]; f.Severity != "note" || f.Message != "#!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (2 of 3): use one" {
		t.Errorf("finding = %+v", f)
	}
}
