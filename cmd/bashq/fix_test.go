package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// fixed runs bashq fix on one script, a.sh, and returns its text after.
func fixed(t *testing.T, script, config string, args ...string) (string, string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, text := range map[string]string{"a.sh": script, ".bashq.yaml": config} {
		if err := os.WriteFile(name, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	if code := run(append([]string{"fix"}, args...), &stdout, &stderr); code != exitOK {
		t.Fatalf("fix: %d %s", code, stderr.String())
	}
	got, err := os.ReadFile("a.sh")
	if err != nil {
		t.Fatal(err)
	}
	return string(got), stdout.String() + stderr.String()
}

func TestFix(t *testing.T) {
	const braces = "rules:\n  braced-variables: {enabled: true}\n"
	for _, tc := range []struct{ name, rule, script, want string }{
		{"-- goes before the first operand", "missing-double-dash",
			"rm -f \"$1\"\ncp a.txt \"$1\"\nchmod -R 755 \"$1\"\ntouch -d \"$1\" \"$2\"\ngrep -q \"$1\" \"$2\"\nsudo mkdir -pm 700 \"$1/x\"\nrm \"${1:?}\"\n",
			"rm -f -- \"$1\"\ncp -- a.txt \"$1\"\nchmod -R -- 755 \"$1\"\ntouch -d \"$1\" -- \"$2\"\ngrep -q -- \"$1\" \"$2\"\nsudo mkdir -pm 700 -- \"$1/x\"\nrm -- \"${1:?}\"\n"},
		{"not before what may be an option", "missing-double-dash",
			"opt=-f\nrm $1 b\nrm \"${opts[@]}\" b\nrm \"$opt\" b\nrm \"${v:+-f}\" b\ncp \"$1\" b -r\ncp \"$1\" b $2\ncp -a . -t \"$1\"\n", ""},
		{"blanks, not those of data nor an escaped one", "trailing-whitespace",
			"echo a  \necho b\t\ncat <<EOF\nc  \nEOF\necho d \\ \nx='e  \n'\n", "echo a\necho b\ncat <<EOF\nc  \nEOF\necho d \\ \nx='e  \n'\n"},
		{"the last line feed", "final-newline", "echo a", "echo a\n"},
		{"then and do", "then-do-same-line",
			"if a\nthen b; fi\nwhile a;\ndo b; done\nfor x in 1 2\n  do b; done\n", "if a; then b; fi\nwhile a; do b; done\nfor x in 1 2; do b; done\n"},
		{"not over a comment, a heredoc or an &", "then-do-same-line",
			"if a # why\nthen b; fi\nif a <<E\nx\nE\nthen b; fi\nwhile a &\ndo b; done\n", ""},
		{"the declarations", "function-keyword",
			"a() { :; }\nb() { :; }\nc() { :; }\nfunction d { :; }\nfunction e() { :; }\nfunction f\n{ :; }\nfunction g (( 1 ))\n", "a() { :; }\nb() { :; }\nc() { :; }\nd() { :; }\ne() { :; }\nf()\n{ :; }\nfunction g (( 1 ))\n"},
		{"every variable of a line", "braced-variables",
			"echo $a \"$b[0]\" ${c}$d $1 $((x + $y))\ncat <<E\n$z\nE\n", "echo ${a} \"${b}[0]\" ${c}${d} $1 $((x + $y))\ncat <<E\n${z}\nE\n"},
		{"in `…`, where the parser's positions are off after a \\", "braced-variables",
			"x=\"`echo \\\"$name\\\" | grep a`\"\n", "x=\"`echo \\\"${name}\\\" | grep a`\"\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := fixed(t, tc.script, braces, "--rule", tc.rule)
			want := tc.want
			if want == "" {
				want = tc.script
			}
			if got != want {
				t.Errorf("fixed to\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func TestFixRemovesDisableCommentsThatTurnOffNothing(t *testing.T) {
	got, out := fixed(t, `#!/usr/bin/env bash
# bashq-disable-next-line error-to-stdout -- old
echo a
echo b # bashq-disable-line error-to-stdout, todo-comment -- old
echo "error: c" # bashq-disable-line error-to-stdout, todo-comment -- its result
# bashq-disable error-to-stdout -- a block
echo d
# bashq-enable error-to-stdout
`, "", "--rule", "error-to-stdout,todo-comment")
	want := `#!/usr/bin/env bash
echo a
echo b
echo "error: c" # bashq-disable-line error-to-stdout -- its result
# bashq-disable error-to-stdout -- a block
echo d
# bashq-enable error-to-stdout
`
	if got != want {
		t.Errorf("fixed to\n%s\nwant\n%s", got, want)
	}
	if out != "a.sh\n4 issues fixed in 1 file: disable-directive 4\n" {
		t.Errorf("out = %q", out)
	}
}

func TestFixLeavesTheRestAlone(t *testing.T) {
	script := "rm \"$1\" # bashq-disable-line missing-double-dash -- the caller checks it\nrm \"$2\"\n"
	got, _ := fixed(t, script, "", "--rule", "missing-double-dash")
	if want := strings.Replace(script, "rm \"$2\"", "rm -- \"$2\"", 1); got != want {
		t.Errorf("a finding turned off is not fixed: got\n%s", got)
	}
	if st, err := os.Stat("a.sh"); err != nil || st.Mode().Perm() != 0o755 {
		t.Errorf("the mode of the file changed: %v %v", st, err)
	}
	if _, out := fixed(t, "echo a\n", "", "--rule", "missing-double-dash"); out != "Nothing to fix\n" {
		t.Errorf("out = %q", out)
	}
}
