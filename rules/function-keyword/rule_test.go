package functionkeyword

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestFunctionKeyword(t *testing.T) {
	_, got := checktest.ProjectFindings(t, "function-keyword", map[string]string{
		"a.sh": "f() { :; }\ng() { :; }\n",
		"b.sh": "function h { :; }\n",
	}, "")
	if got != "b.sh:1:h" {
		t.Errorf("findings = %q", got)
	}
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"one style", map[string]string{"a.sh": "function f { :; }\n", "b.sh": "function g { :; }\n"}, ""},
		{"keyword majority", map[string]string{"a.sh": "function f { :; }\nfunction g { :; }\nh() { :; }\n"}, "a.sh:3:h"},
		{"tie prefers f()", map[string]string{"a.sh": "f() { :; }\nfunction g() { :; }\n"}, "a.sh:2:g"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "function-keyword", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := checktest.ProjectFindings(t, "function-keyword", map[string]string{"a.sh": "f() { :; }\ng() { :; }\nfunction h { :; }\n"}, "")
	if f := fs[0]; f.Severity != "note" || f.Message != "h is declared as function f, the project declares functions as f() (2 of 3): use one style" {
		t.Errorf("finding = %+v", f)
	}
}
