package check

import (
	"strings"
	"testing"
)

func TestFinalNewline(t *testing.T) {
	runCases(t, "final-newline", "", []ruleCase{
		{"missing", "echo hi", "1:"},
		{"present", "echo hi\n", ""},
		{"empty file", "", ""},
		{"missing after a function", "f() {\n  :\n}", "1:"},
	})
	fs, _ := findingsOf(t, "final-newline", "echo hi", "")
	if f := fs[0]; f.Function != "" || f.Severity != "note" || f.Message != "file does not end with a line feed: add one" {
		t.Errorf("finding = %+v", f)
	}
}

func TestTrailingWhitespace(t *testing.T) {
	runCases(t, "trailing-whitespace", "", []ruleCase{
		{"spaces", "echo hi  \n", "1:(top level)"},
		{"heredoc body is data", "cat <<EOF\nkeep these  \nEOF\n", ""},
		{"multi-line string is data", "echo \"a  \nb\"\n", ""},
		{"after the closing quote", "echo \"a\nb\"  \n", "2:(top level)"},
		{"single quotes", "echo 'a \nb'\n", ""},
		{"tabs", "f() {\n  echo hi\t\n}\n", "2:f"},
		{"dash heredoc body", "cat <<-EOF\n\tx \n\tEOF\n", ""},
		{"line after a heredoc", "cat <<EOF\nx\nEOF\necho  \n", "4:(top level)"},
		{"comment", "# note  \necho hi\n", "1:(top level)"},
		{"blank line of blanks", "echo a\n   \necho b\n", "2:(top level)"},
		{"crlf alone is no blank", "echo hi\r\n", ""},
	})
	fs, _ := findingsOf(t, "trailing-whitespace", "echo hi  \n", "")
	if f := fs[0]; f.Col != 8 || f.Message != "line ends with blanks: remove them" {
		t.Errorf("finding = %+v", f)
	}
}

func TestThenDoSameLine(t *testing.T) {
	runCases(t, "then-do-same-line", "", []ruleCase{
		{"then alone", "if a\nthen\n  b\nfi\n", "2:(top level)"},
		{"same line", "if a; then\n  b\nfi\n", ""},
		{"do alone after for", "f() {\n  for x in a b\n  do\n    :\n  done\n}\n", "3:f"},
		{"do alone after while", "while a\ndo\n  :\ndone\n", "2:(top level)"},
		{"for without in", "for x\ndo :; done\n", "2:(top level)"},
		{"c-style for", "for ((i = 0; i < 3; i++))\ndo :; done\n", "2:(top level)"},
		{"same line do", "for x in a; do :; done\nuntil b; do :; done\n", ""},
		{"elif then alone", "if a; then :\nelif b\nthen :\nfi\n", "3:(top level)"},
		{"condition over lines, then on its last", "if a &&\n  b; then\n  :\nfi\n", ""},
		{"one-liner", "if a; then b; fi\n", ""},
	})
	fs, _ := findingsOf(t, "then-do-same-line", "if a\nthen :; fi\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "then is alone on its line: put it after the condition, `; then`" {
		t.Errorf("finding = %+v", f)
	}
}

func TestTestBrackets(t *testing.T) {
	runCases(t, "test-brackets", "", []ruleCase{
		{"single bracket in bash", "#!/bin/bash\nif [ -n \"$1\" ]; then :; fi\n", "2:(top level)"},
		{"test command", "#!/usr/bin/env bash\nf() {\n  test -f x && echo\n}\n", "3:f"},
		{"env -S bash", "#!/usr/bin/env -S bash -e\n[ -d x ] || exit\n", "2:(top level)"},
		{"double brackets", "#!/bin/bash\n[[ -n $1 ]]\n", ""},
		{"sh script is exempt", "#!/bin/sh\n[ -n \"$1\" ]\n", ""},
		{"dash script is exempt", "#!/bin/dash\ntest -f x\n", ""},
		{".sh without shebang may be POSIX", "[ -n \"$1\" ]\n", ""},
		{"zsh has [[", "#!/bin/zsh\n[ -n \"$1\" ]\n", "2:(top level)"},
		{"words in a string", "#!/bin/bash\necho '[ test ]' test\n", ""},
		{"in a command substitution", "#!/bin/bash\nx=$([ -f y ] && echo y)\n", "2:(top level)"},
	})
	fs, _ := findingsOf(t, "test-brackets", "#!/bin/bash\n[ -n \"$1\" ]\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "[ in a bash script: use [[ … ]], which does not split words nor expand globs" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := projectFindingsOf(t, "test-brackets", map[string]string{"lib.bash": "[ -n \"$1\" ]\n"}, ""); got != "lib.bash:1:(top level)" {
		t.Errorf(".bash without shebang: %q", got)
	}
}

func TestBracedVariables(t *testing.T) {
	runCases(t, "braced-variables", "", []ruleCase{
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
	fs, _ := findingsOf(t, "braced-variables", "echo \"x $name\"\n", "")
	if f := fs[0]; f.Col != 9 || f.Message != "$name has no braces: write ${name}" {
		t.Errorf("finding = %+v", f)
	}
}

func TestOneStatementPerLine(t *testing.T) {
	runCases(t, "one-statement-per-line", "", []ruleCase{
		{"two commands", "cd build; make\n", "1:(top level)"},
		{"background then a command", "sleep 1 & wait\n", "1:(top level)"},
		{"and list is one statement", "cd build && make\n", ""},
		{"if then on one line", "if a; then\n  b\nfi\n", ""},
		{"if one-liner with one command", "if a; then b; fi\n", ""},
		{"then body with two", "if a; then b; c; fi\n", "1:(top level)"},
		{"loop body with two", "f() {\n  for x in a; do b; c; done\n}\n", "2:f"},
		{"while body over lines", "while a; do\n  b; c\ndone\n", "2:(top level)"},
		{"one-line function", "die() { echo \"$*\" >&2; exit 1; }\n", ""},
		{"one-line guard block", "f() {\n  cd x || { echo no >&2; return 1; }\n}\n", ""},
		{"one-line subshell", "(cd x; make)\n", ""},
		{"block over lines", "{\n  a; b\n}\n", "2:(top level)"},
		{"case branch", "case $1 in\n  -h) usage; exit 0 ;;\nesac\n", ""},
		{"command substitution", "x=$(cd y; pwd)\n", ""},
		{"three on one line, one finding", "a; b; c\n", "1:(top level)"},
		{"separate lines", "a\nb\n", ""},
	})
	fs, _ := findingsOf(t, "one-statement-per-line", "cd build; make\n", "")
	if f := fs[0]; f.Col != 11 || f.Message != "several commands on one line: put each on its own line" {
		t.Errorf("finding = %+v", f)
	}
}

func TestIndentation(t *testing.T) {
	runCases(t, "indentation", "", []ruleCase{
		{"three spaces", "f() {\n   echo hi\n}\n", "2:f"},
		{"two and four spaces", "f() {\n  if a; then\n    b\n  fi\n}\n", ""},
		{"tab in space mode", "f() {\n\techo hi\n}\n", "2:f"},
		{"one finding per function", "f() {\n   a\n   b\n}\ng() {\n echo\n}\n", "2:f 6:g"},
		{"top level", "if a; then\n b\nfi\n", "2:(top level)"},
		{"heredoc body is data", "cat <<EOF\n   x\nEOF\n", ""},
		{"multi-line string is data", "echo \"a\n   b\"\n", ""},
		{"continuation is aligned", "cmd --a \\\n     --b\nx |\n   y\na &&\n   b\na ||\n   b\n", ""},
		{"blank lines", "f() {\n\n   \n  :\n}\n", ""},
	})
	fs, _ := findingsOf(t, "indentation", "f() {\n   a\n   b\n}\n", "")
	if f := fs[0]; f.Value != 2 || f.Col != 1 || f.Message != "2 lines are not indented with 2 spaces" {
		t.Errorf("finding = %+v", f)
	}
	tabs := "rules:\n  indentation: {options: {indent: tab}}\n"
	if _, got := findingsOf(t, "indentation", "f() {\n\tif a; then\n\t\tb\n\tfi\n}\n", tabs); got != "" {
		t.Errorf("tabs: %q", got)
	}
	fs, got := findingsOf(t, "indentation", "f() {\n  echo\n}\n", tabs)
	if got != "2:f" || fs[0].Message != "1 line is not indented with tabs" {
		t.Errorf("spaces in tab mode: %q %+v", got, fs)
	}
	if _, got := findingsOf(t, "indentation", "f() {\n  echo\n}\n", "rules:\n  indentation: {options: {indent: \"4\"}}\n"); got != "2:f" {
		t.Errorf("4 spaces: %q", got)
	}
	if _, got := findingsOf(t, "indentation", "f() {\n   echo\n}\n", "rules:\n  indentation: {options: {indent: \"0\"}}\n"); got != "2:f" {
		t.Errorf("0 means tabs: %q", got)
	}
	if _, err := Resolve(cfgWith(t, "rules:\n  indentation: {options: {indent: wide}}\n")); err == nil {
		t.Errorf("invalid option: want a configuration error")
	}
}

func TestFormatting(t *testing.T) {
	runCases(t, "formatting", "", []ruleCase{
		{"spacing", "f() {\n  echo   hi\n}\n", "2:f"},
		{"formatted", "#!/bin/bash\n# Says hi.\nf() {\n  if [[ -n $1 ]]; then\n    echo \"hi $1\" # greet\n  fi\n}\n\nf \"$@\"\n", ""},
		{"heredoc kept", "cat <<EOF\n  as   is\nEOF\n", ""},
		{"then on its own line", "if a\nthen\n  b\nfi\n", "1:(top level)"},
		{"tab indent in 2-space mode", "f() {\n\techo\n}\n", "2:f"},
		{"empty file", "", ""},
	})
	fs, _ := findingsOf(t, "formatting", "a\nf() {\n  echo   hi\n}\nb\n", "")
	if f := fs[0]; f.Line != 3 || f.Value != 1 || f.Message != "file is not formatted like shfmt formats it (1 line differs from here): run shfmt -i 2 -w a.sh" {
		t.Errorf("finding = %+v", f)
	}
	tabs := "rules:\n  formatting: {options: {indent: tab}}\n"
	if _, got := findingsOf(t, "formatting", "f() {\n\techo hi\n}\n", tabs); got != "" {
		t.Errorf("tabs: %q", got)
	}
	fs, got := findingsOf(t, "formatting", "f() {\n  a\n  b\n}\n", tabs)
	if got != "2:f" || !strings.HasSuffix(fs[0].Message, "(2 lines differ from here): run shfmt -w a.sh") {
		t.Errorf("spaces in tab mode: %q %+v", got, fs)
	}
	if _, err := Resolve(cfgWith(t, "rules:\n  formatting: {options: {indent: x}}\n")); err == nil {
		t.Errorf("invalid option: want a configuration error")
	}
}

// braced-variables is off by default: it reports every $var of most
// scripts, and only projects that adopt the convention turn it on.
func TestBracedVariablesIsOffByDefault(t *testing.T) {
	project(t, map[string]string{"a.sh": "echo \"$x\"\n"})
	r, err := Run(Options{Config: cfgWith(t, "shellcheck: {enabled: never}\n"), Paths: []string{"a.sh"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range r.New {
		if f.Rule == "braced-variables" {
			t.Errorf("braced-variables runs by default: %s", f.Message)
		}
	}
	r, _ = Run(Options{Config: cfgWith(t, "rules:\n  braced-variables: {enabled: true}\nshellcheck: {enabled: never}\n"), Paths: []string{"a.sh"}})
	if got := rules(r.New); !strings.Contains(got, "braced-variables@a.sh") {
		t.Errorf("enabled in the configuration: findings = %s", got)
	}
}
