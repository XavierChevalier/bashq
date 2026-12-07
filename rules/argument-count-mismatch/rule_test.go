package argumentcountmismatch

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestArgumentCountMismatch(t *testing.T) {
	_, got := checktest.ProjectFindings(t, "argument-count-mismatch", map[string]string{
		"a.sh": "greet() {\n  echo \"hello $1\"\n}\ngreet bob alice\n",
	}, "")
	if got != "a.sh:4:(top level)" {
		t.Errorf("findings = %q", got)
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"right count", map[string]string{"a.sh": "f() { echo \"$1 $2\"; }\nf a \"b c\"\n"}, ""},
		{"no parameter, an argument", map[string]string{"a.sh": "f() { echo hi; }\nf x\n"}, "a.sh:2:(top level)"},
		{"too few", map[string]string{"a.sh": "copy() { cp \"$1\" \"$2\"; }\ncopy src\n"}, "a.sh:2:(top level)"},
		{"optional: tested", map[string]string{"a.sh": "f() {\n  if [[ -n $2 ]]; then echo \"$2\"; fi\n  echo \"$1\"\n}\nf a\n"}, ""},
		{"optional: default", map[string]string{"a.sh": "f() { echo \"$1\" \"${2:-none}\"; }\nf a\n"}, ""},
		{"variadic: $@", map[string]string{"a.sh": "f() { printf '%s\\n' \"$@\"; }\nf a b c\n"}, ""},
		{"variadic: $# and shift", map[string]string{"a.sh": "f() { (( $# )) || return; echo \"$1\"; }\nf a b\ng() { shift; echo \"$1\"; }\ng a b\n"}, ""},
		{"an unquoted variable may be any number of words", map[string]string{"a.sh": "f() { echo \"$1\"; }\nf $opts\ncopy() { cp \"$1\" \"$2\"; }\ncopy $files\n"}, ""},
		{"eval reads the parameters in a string", map[string]string{"a.sh": "append() { eval \"$1=\\$$1\\$2\"; }\nappend out x\nrun() ( eval \"$env\" '\"$@\"' )\nrun ls -l\n"}, ""},
		{"a parameter forwarded to a function is that function's business", map[string]string{"a.sh": "inner() { echo \"$1\" \"${2:-}\"; }\nouter() { inner \"$1\" \"$2\"; }\nouter x\n"}, ""},
		{"a parameter some calls pass is optional", map[string]string{"a.sh": "usage() { echo usage; exit $1; }\nusage 1\nusage\n"}, ""},
		{"an uncountable word before a certain one", map[string]string{"a.sh": "f() { echo \"$1\" \"$2\" \"$3\"; }\nf $opts x\n"}, ""},
		{"an array or a glob", map[string]string{"a.sh": "f() { echo \"$1\"; }\nf \"${list[@]}\"\nf *.txt\n"}, ""},
		{"defined twice: not sure which runs", map[string]string{"a.sh": "if x; then f() { :; }; else f() { echo \"$1\"; }; fi\nf a b\n"}, ""},
		{"across a sourced library", map[string]string{
			"lib.sh": "log() { echo \"$1\" >&2; }\n",
			"run.sh": "#!/bin/bash\n. ./lib.sh\nlog error \"$msg\"\n",
		}, "run.sh:3:(top level)"},
		{"an unrelated script calls a command of that name", map[string]string{
			"lib.sh": "log() { echo \"$1\" >&2; }\n",
			"run.sh": "#!/bin/bash\nlog error \"$msg\"\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "argument-count-mismatch", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	for script, want := range map[string]string{
		"f() { echo hi; }\nf x y\n":            "f is called with 2 arguments but reads none: remove them, or use them",
		"f() { echo \"$1\"; }\nf x y\n":        "f is called with 2 arguments but reads only up to $1: remove the extra ones, or use them",
		"f() { echo \"$1\" \"$3\"; }\nf x y\n": "f reads $3 but is called with 2 arguments: pass them all, or give $3 a default",
	} {
		fs, _ := checktest.ProjectFindings(t, "argument-count-mismatch", map[string]string{"a.sh": script}, "")
		if len(fs) != 1 || fs[0].Message != want {
			t.Errorf("%q: findings = %+v, want %q", script, fs, want)
		}
	}
}
