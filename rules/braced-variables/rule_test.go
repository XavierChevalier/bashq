package bracedvariables

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestBracedVariables(t *testing.T) {
	checktest.Cases(t, "braced-variables", "", []checktest.Case{
		{"unbraced", "echo \"$name\"\n", "1:(top level)"},
		{"braced", "echo \"${name}\" \"${x:-y}\"\n", ""},
		{"positional and special", "echo \"$1\" \"$@\" \"$#\" \"$?\" \"$$\" \"$!\" \"$*\" \"$0\" \"$-\"\n", ""},
		{"one per line", "f() {\n  echo \"$a $b\"\n  echo $c\n}\n", "2:f 3:f"},
		{"arithmetic needs no $", "echo $(( $n + 1 ))\n(( $i > 0 ))\nlet x=$y\nfor ((i=$a; i<3; i++)); do :; done\n", ""},
		{"in a command substitution", "x=$(echo $y)\n", "1:(top level)"},
		{"in a test", "[[ -n $v ]]\n", "1:(top level)"},
		{"in a heredoc body", "cat <<EOF\nhello $who\nEOF\n", "2:(top level)"},
		{"quoted heredoc is text", "cat <<'EOF'\nhello $who\nEOF\n", ""},
		{"single quotes are text", "echo '$v'\n", ""},
	})
	fs, _ := checktest.Findings(t, "braced-variables", "echo \"x $name\"\n", "")
	if f := fs[0]; f.Col != 9 || f.Message != "$name has no braces: write ${name}" {
		t.Errorf("finding = %+v", f)
	}
}

// braced-variables is off by default: it reports every $var of most
// scripts, and only projects that adopt the convention turn it on.
func TestBracedVariablesIsOffByDefault(t *testing.T) {
	checktest.Project(t, map[string]string{"a.sh": "echo \"$x\"\n"})
	r, err := check.Run(check.Options{Config: checktest.Config(t, "shellcheck: {enabled: never}\n"), Paths: []string{"a.sh"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range r.New {
		if f.Rule == "braced-variables" {
			t.Errorf("braced-variables runs by default: %s", f.Message)
		}
	}
	r, _ = check.Run(check.Options{Config: checktest.Config(t, "rules:\n  braced-variables: {enabled: true}\nshellcheck: {enabled: never}\n"), Paths: []string{"a.sh"}})
	var got []string
	for _, f := range r.New {
		got = append(got, f.Rule+"@"+f.Path+":"+f.Function)
	}
	if !strings.Contains(strings.Join(got, " "), "braced-variables@a.sh") {
		t.Errorf("enabled in the configuration: findings = %s", strings.Join(got, " "))
	}
}
