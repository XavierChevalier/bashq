package fileextension

import (
	"os"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFileExtension(t *testing.T) {
	if got := checktest.FileModeFindings(t, "file-extension", "deploy.sh", "#!/bin/bash\necho hi\n", 0o755); got != "1::deploy.sh is an executable with an extension: name it deploy, and keep .sh for libraries" {
		t.Errorf("executable .sh: %q", got)
	}
	for _, tc := range []struct {
		name string
		mode os.FileMode
		want string
	}{
		{"deploy", 0o755, ""},
		{"lib.sh", 0o644, ""},
		{"run.bash", 0o700, "1::run.bash is an executable with an extension: name it run, and keep .bash for libraries"},
	} {
		if got := checktest.FileModeFindings(t, "file-extension", tc.name, "#!/bin/bash\necho hi\n", tc.mode); got != tc.want {
			t.Errorf("%s %o: %q, want %q", tc.name, tc.mode, got, tc.want)
		}
	}
}
