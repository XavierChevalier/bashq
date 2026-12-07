package identicalfunctions

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestIdenticalFunctions(t *testing.T) {
	body := "{\n  local dir=\"$1\"\n  mkdir -p \"$dir\"\n  chmod 700 \"$dir\"\n}\n"
	_, got := checktest.ProjectFindings(t, "identical-functions", map[string]string{
		"a.sh": "make_dir() " + body,
		"b.sh": "echo start\nprepare() " + body,
	}, "")
	if got != "b.sh:2:prepare" {
		t.Errorf("findings = %q", got)
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"same file, other layout", map[string]string{
			"a.sh": "a() " + body + "b() { local dir=\"$1\"; mkdir -p \"$dir\"; chmod 700 \"$dir\"; }\n",
		}, "a.sh:6:b"},
		{"different bodies", map[string]string{
			"a.sh": "a() " + body + "b() { local dir=\"$1\"; mkdir -p \"$dir\"; chmod 755 \"$dir\"; }\n",
		}, ""},
		{"same name twice in a file is duplicate-function's", map[string]string{
			"a.sh": "a() " + body + "a() " + body,
		}, ""},
		{"same name in two scripts is a copy", map[string]string{
			"a.sh": "a() " + body,
			"b.sh": "a() " + body,
		}, "b.sh:1:a"},
		{"a subshell body is another behaviour", map[string]string{
			"a.sh": "a() " + body + "b() ( local dir=\"$1\"; mkdir -p \"$dir\"; chmod 700 \"$dir\" )\n",
		}, ""},
		{"short bodies are not compared", map[string]string{
			"a.sh": "a() { echo \"$1\" >&2; }\nb() { echo \"$1\" >&2; }\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "identical-functions", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := checktest.ProjectFindings(t, "identical-functions", map[string]string{"a.sh": "a() " + body + "b() " + body}, "")
	if f := fs[0]; f.Message != "b has the same body as a at a.sh:1: keep one, in a library both source" {
		t.Errorf("finding = %+v", f)
	}
}
