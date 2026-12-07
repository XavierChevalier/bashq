package duplicatefunction

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDuplicateFunction(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"a script redefines a function of the library it sources", map[string]string{
			"lib/log.sh": "log() { echo \"$1\"; }\n",
			"run.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog() { printf '%s\\n' \"$1\"; }\n",
		}, "run.sh:2:log"},
		{"independent scripts may both define usage", map[string]string{
			"a.sh": "usage() { echo a; }\n",
			"b.sh": "usage() { echo b; }\n",
		}, ""},
		{"twice at the top level of one file", map[string]string{
			"a.sh": "f() { echo 1; }\nf() { echo 2; }\n",
		}, "a.sh:2:f"},
		{"alternatives in an if", map[string]string{
			"a.sh": "if mac; then\n  f() { echo 1; }\nelse\n  f() { echo 2; }\nfi\n",
		}, ""},
		{"two libraries sourced by one script", map[string]string{
			"a.sh":    ". ./lib1.sh\n. ./lib2.sh\n",
			"lib1.sh": "f() { echo 1; }\n",
			"lib2.sh": "f() { echo 2; }\n",
		}, "lib2.sh:1:f"},
		{"the script's definition after the source replaces the library's", map[string]string{
			"app.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog() { echo app; }\n",
			"lib/log.sh": "log() { echo lib; }\n",
		}, "app.sh:2:log"},
		{"the library sourced after the script's definition replaces it", map[string]string{
			"app.sh":     "log() { echo app; }\nsource lib/log.sh\n",
			"lib/log.sh": "log() { echo lib; }\n",
		}, "lib/log.sh:1:log"},
		{"libraries in the order the script sources them", map[string]string{
			"a.sh":    ". ./lib2.sh\n. ./lib1.sh\n",
			"lib1.sh": "f() { echo 1; }\n",
			"lib2.sh": "f() { echo 2; }\n",
		}, "lib1.sh:1:f"},
		{"two tools each source the lib/log.sh beside them", map[string]string{
			"a/run.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog x\n",
			"a/lib/log.sh": "log() { echo a; }\n",
			"b/run.sh":     "source \"$(dirname \"$0\")/lib/log.sh\"\nlog x\n",
			"b/lib/log.sh": "log() { echo b; }\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "duplicate-function", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := checktest.ProjectFindings(t, "duplicate-function", map[string]string{"a.sh": "f() { :; }\nf() { :; }\n"}, "")
	if f := fs[0]; f.Message != "f is already defined at a.sh:1: this definition replaces it" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.ProjectFindings(t, "duplicate-function", map[string]string{
		"app.sh":     "log() { echo app; }\nsource lib/log.sh\n",
		"lib/log.sh": "log() { echo lib; }\n",
	}, "")
	if f := fs[0]; f.Message != "log is already defined at app.sh:1: this definition replaces it" {
		t.Errorf("finding = %+v", f)
	}
}
