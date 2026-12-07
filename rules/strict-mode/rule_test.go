package strictmode

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestStrictMode(t *testing.T) {
	checktest.Cases(t, "strict-mode", "", []checktest.Case{
		{"set -euo pipefail", "#!/bin/bash\nset -euo pipefail\n", ""},
		{"separate flags", "#!/usr/bin/env bash\nset -e -u -o pipefail\n", ""},
		{"long names", "#!/usr/bin/env bash\nset -o errexit -o nounset -o pipefail\n", ""},
		{"split over two sets", "#!/bin/bash\nset -eu\nset -o pipefail\n", ""},
		{"with -E and -x", "#!/bin/bash\nset -Eeuxo pipefail\n", ""},
		{"in the shebang", "#!/bin/bash -eu\nset -o pipefail\n", ""},
		{"env -S shebang", "#!/usr/bin/env -S bash -euo pipefail\necho hi\n", ""},
		{"nothing", "#!/bin/bash\necho hi\n", "1:"},
		{"set -e alone", "#!/bin/bash\nset -e\n", "1:"},
		{"turned off again", "#!/bin/bash\nset -euo pipefail\nset +u\n", "1:"},
		{"sh needs no pipefail", "#!/bin/sh\nset -eu\n", ""},
		{"sh without -u", "#!/bin/sh\nset -e\n", "1:"},
		{"inside a function does not count", "#!/bin/bash\nmain() {\n  set -euo pipefail\n}\nmain\n", "1:"},
		{"a library has no shebang", "f() { :; }\n", ""},
	})
	fs, _ := checktest.Findings(t, "strict-mode", "#!/bin/bash\nset -e\n", "")
	if f := fs[0]; f.Function != "" || f.Message != "script does not set nounset, pipefail: an error does not stop it; start it with set -euo pipefail" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "strict-mode", "#!/bin/sh\necho\n", "")
	if !strings.HasSuffix(fs[0].Message, "set errexit, nounset: an error does not stop it; start it with set -eu") {
		t.Errorf("sh message = %q", fs[0].Message)
	}
}
