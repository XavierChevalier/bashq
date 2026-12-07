package setuid

import (
	"os"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSetuid(t *testing.T) {
	if got := checktest.FileModeFindings(t, "setuid", "run", "#!/bin/bash\necho hi\n", 0o755|os.ModeSetuid); got != "1::script has the setuid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command" {
		t.Errorf("setuid: %q", got)
	}
	if got := checktest.FileModeFindings(t, "setuid", "run", "#!/bin/bash\n", 0o755|os.ModeSetuid|os.ModeSetgid); !strings.Contains(got, "has the setuid and setgid bits: most kernels ignore them") {
		t.Errorf("both: %q", got)
	}
	if got := checktest.FileModeFindings(t, "setuid", "run", "#!/bin/bash\n", 0o755|os.ModeSetgid); !strings.Contains(got, "has the setgid bit") {
		t.Errorf("setgid: %q", got)
	}
	if got := checktest.FileModeFindings(t, "setuid", "run", "#!/bin/bash\n", 0o755); got != "" {
		t.Errorf("plain: %q", got)
	}
	if rule, _ := check.Lookup("setuid"); rule.Severity != "error" {
		t.Errorf("severity = %s", rule.Severity)
	}
}
