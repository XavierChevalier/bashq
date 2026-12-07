package check

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestVariableNaming(t *testing.T) {
	runCases(t, "variable-naming", "", []ruleCase{
		{"camel case local", "f() {\n  local myVar=1\n}\n", "2:f"},
		{"snake case", "f() {\n  local my_var=1 _x n2\n  declare a\n  typeset b\n}\n", ""},
		{"shell variables made local", "f() {\n  local IFS=, OPTIND LC_ALL=C PATH TMOUT\n}\n", ""},
		{"globals are not locals", "f() {\n  export Out=1\n  readonly Max=2\n  declare -g Seen=3\n}\n", ""},
		{"a local constant may be uppercase", "f() {\n  local -r MAX_TRIES=3\n  declare -r -i LIMIT=2\n}\n", ""},
		{"a local constant may be lowercase", "f() {\n  local -r max_tries=3\n}\n", ""},
		{"a local constant in camel case", "f() {\n  local -r maxTries=3\n}\n", "2:f"},
		{"an exported local is still a local", "f() {\n  declare -x hostName\n  local -x userName\n}\n", "2:f 3:f"},
		{"an exported local may be named like either", "f() {\n  declare -x host_name\n  local -x NO_COLOR=1\n}\n", ""},
		{"top level is not a local", "myVar=1\ndeclare otherVar\n", ""},
		{"nested function reported once", "f() {\n  g() {\n    local badName\n  }\n}\n", "3:g"},
	})
	fs, _ := findingsOf(t, "variable-naming", "f() {\n  local myVar=1\n}\n", "")
	if f := fs[0]; f.Col != 9 || f.Severity != "warning" || f.Message != "variable name myVar does not match ^[a-z_][a-z0-9_]*$" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := findingsOf(t, "variable-naming", "f() {\n  local myVar my_var\n}\n", "rules:\n  variable-naming: {pattern: '^[a-z][A-Za-z]*$'}\n"); got != "2:f" {
		t.Errorf("custom pattern: %q", got)
	}
}

func TestMissingReadonly(t *testing.T) {
	runCases(t, "missing-readonly", "", []ruleCase{
		{"assigned once", "#!/bin/bash\nRELEASES=/srv/app\necho \"$RELEASES\"\n", "2:(top level)"},
		{"quoted value", "#!/bin/bash\nNAME='my app'\nURL=\"https://x\"\n", "2:(top level) 3:(top level)"},
		{"already readonly", "#!/bin/bash\nreadonly RELEASES=/srv/app\nA=1\nreadonly A\n", ""},
		{"reassigned", "#!/bin/bash\nVERBOSE=false\nVERBOSE=true\n", ""},
		{"changed in a function", "#!/bin/bash\nCOUNT=0\nf() { COUNT=1; }\n", ""},
		{"changed by read, for, arithmetic, unset", "#!/bin/bash\nA=1\nB=1\nC=0\nD=1\nread -r A\nfor B in x; do :; done\n(( C++ ))\nunset D\n", ""},
		{"used as a prefix", "#!/bin/bash\nLANG=C\nLANG=fr sort f\n", ""},
		{"exported", "#!/bin/bash\nAPP=/srv\nexport APP\n", ""},
		{"local of the same name elsewhere", "#!/bin/bash\nN=3\nf() { local N=1; }\n", ""},
		{"value with an expansion", "#!/bin/bash\nDIR=$(pwd)\nLOG=\"$HOME/log\"\n", ""},
		{"append and arrays", "#!/bin/bash\nA+=x\nB=(1 2)\nC[0]=1\n", ""},
		{"inside a block", "#!/bin/bash\nif x; then\n  MODE=fast\nfi\n", ""},
		{"a library may be sourced twice", "RELEASES=/srv/app\n", ""},
		{"prefix of a command is no global", "#!/bin/bash\nTZ=UTC date\n", ""},
		{"default assignment", "#!/bin/sh\nMODE=fast\n: \"${MODE:=slow}\"\nLEVEL=1\necho ${LEVEL=2}\n", ""},
		{"printf -v and getopts", "#!/bin/bash\nOUT=x\nOPT=y\nprintf -v OUT '%s' z\ngetopts ab OPT\n", ""},
	})
	fs, _ := findingsOf(t, "missing-readonly", "#!/bin/bash\nRELEASES=/srv/app\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "RELEASES is assigned once and never changed: declare it readonly" {
		t.Errorf("finding = %+v", f)
	}
}

func TestMainFunction(t *testing.T) {
	body := strings.Repeat("echo step\n", 55)
	runCases(t, "main-function", "", []ruleCase{
		{"long script with top-level code", "#!/bin/bash\n" + body, "1:"},
		{"short script", "#!/bin/bash\n" + strings.Repeat("echo step\n", 40), ""},
		{"main called last", "#!/bin/bash\nset -euo pipefail\nreadonly A=1\nB=2\nsource lib.sh\nmain() {\n" + body + "}\nmain \"$@\"\n", ""},
		{"guarded main", "#!/bin/bash\nmain() {\n" + body + "}\n[[ \"${BASH_SOURCE[0]}\" == \"$0\" ]] && main \"$@\"\n", ""},
		{"if-guarded main", "#!/bin/bash\nmain() {\n" + body + "}\nif [[ \"${BASH_SOURCE[0]}\" == \"$0\" ]]; then\n  main \"$@\"\nfi\n", ""},
		{"code before main", "#!/bin/bash\ncd /srv\nmain() {\n" + body + "}\nmain \"$@\"\n", "1:"},
		{"a library has no main", strings.Repeat("echo step\n", 60), ""},
	})
	fs, _ := findingsOf(t, "main-function", "#!/bin/bash\n"+body, "")
	if f := fs[0]; f.Value != 56 || f.Max != 50 || f.Function != "" ||
		f.Message != "script is 56 lines long and runs its code at the top level: move it into a main function, called last with main \"$@\" (max 50)" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := findingsOf(t, "main-function", "#!/bin/bash\n"+body, "rules:\n  main-function: {max: 56}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
}

func TestFunctionsFirst(t *testing.T) {
	runCases(t, "functions-first", "", []ruleCase{
		{"function after code", "echo start\nf() { :; }\n", "2:f"},
		{"setup before functions", "#!/bin/bash\nset -eu\nreadonly A=1\nB=2\nsource lib.sh\ntrap 'rm -f x' EXIT\nf() { :; }\ng() { :; }\nf\n", ""},
		{"every function after", "f() { :; }\ncd /srv\ng() { :; }\nh() { :; }\n", "3:g 4:h"},
		{"nested functions are not top level", "f() {\n  g() { :; }\n}\necho x\n", ""},
	})
	fs, _ := findingsOf(t, "functions-first", "echo start\nf() {\n  :\n}\n", "")
	if f := fs[0]; f.Severity != "note" || f.EndLine != 4 || f.Message != "f is defined after code that runs (line 1): define the functions first, after the constants" {
		t.Errorf("finding = %+v", f)
	}
}

func TestFunctionKeyword(t *testing.T) {
	_, got := projectFindingsOf(t, "function-keyword", map[string]string{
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
			if _, got := projectFindingsOf(t, "function-keyword", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := projectFindingsOf(t, "function-keyword", map[string]string{"a.sh": "f() { :; }\ng() { :; }\nfunction h { :; }\n"}, "")
	if f := fs[0]; f.Severity != "note" || f.Message != "h is declared as function f, the project declares functions as f() (2 of 3): use one style" {
		t.Errorf("finding = %+v", f)
	}
}

func TestFileComment(t *testing.T) {
	runCases(t, "file-comment", "", []ruleCase{
		{"no comment", "#!/bin/bash\nset -eu\n", "1:"},
		{"comment after the shebang", "#!/bin/bash\n# Deploys the app.\nset -eu\n", ""},
		{"blank line then comment", "#!/bin/bash\n\n# Deploys the app.\n", ""},
		{"library starting with a comment", "# Network helpers.\nf() { :; }\n", ""},
		{"library without", "f() { :; }\n", "1:"},
		{"directive alone is no comment", "#!/bin/bash\n# shellcheck disable=SC2034\nset -eu\n", "1:"},
		{"comment after a directive", "#!/bin/bash\n# shellcheck shell=bash\n# Deploys the app.\n", ""},
		{"comment further down does not count", "#!/bin/bash\nset -eu\n# Deploys the app.\n", "1:"},
	})
	fs, _ := findingsOf(t, "file-comment", "set -eu\n", "")
	if f := fs[0]; f.Function != "" || f.Message != "file does not start with a comment: say what it does, and how to use it" {
		t.Errorf("finding = %+v", f)
	}
}

func TestFunctionCommentSections(t *testing.T) {
	runCases(t, "function-comment-sections", "", []ruleCase{
		{"comment says nothing of the arguments", "# Copies a file.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", "2:cp_file"},
		{"Arguments section", "# Copies a file.\n# Arguments:\n#   source, destination\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"placeholders", "# Copies <src> to <dst>.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"dollar one", "# Copies $1 to $2.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"no argument read", "# Prints the date.\nnow() {\n  date\n}\n", ""},
		{"no comment: function-comment's job", "cp_file() {\n  cp \"$1\" \"$2\"\n}\n", ""},
		{"all the arguments", "# Runs a command.\nrun() {\n  \"$@\"\n}\n", "2:run"},
		{"shift", "# Parses options.\nparse() {\n  shift\n}\n", "2:parse"},
		{"directive above is skipped", "# Copies $1.\n# shellcheck disable=SC2034\ncp_file() {\n  cp \"$1\" x\n}\n", ""},
		{"arguments of a nested function", "# Does a thing.\nouter() {\n  # Inner.\n  inner() { echo \"$1\"; }\n}\n", "4:inner"},
	})
	fs, _ := findingsOf(t, "function-comment-sections", "# Copies a file.\ncp_file() {\n  cp \"$1\" \"$2\"\n}\n", "")
	if f := fs[0]; f.Severity != "note" || f.EndLine != 4 ||
		f.Message != "the comment of cp_file does not describe the arguments it reads: add an Arguments: section, or name them ($1, <name>)" {
		t.Errorf("finding = %+v", f)
	}
}

func TestTodoFormat(t *testing.T) {
	runCases(t, "todo-format", "", []ruleCase{
		{"no owner", "# TODO: retry\necho hi\n", "1:(top level)"},
		{"owner", "# TODO(alice): retry\n# FIXME(bob): quote\necho hi\n", ""},
		{"every marker", "# FIXME quote it\n# XXX\n# HACK: x\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"trailing comment", "f() {\n  echo hi # TODO make it quiet\n}\n", "2:f"},
		{"marker in the middle", "# retry three times, TODO(alice): make it a flag\n# see TODO below\n", "2:(top level)"},
		{"no marker", "# TODOS and todo are fine\n", ""},
	})
	fs, _ := findingsOf(t, "todo-format", "# TODO: retry\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != `TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …)` {
		t.Errorf("finding = %+v", f)
	}
	if _, got := findingsOf(t, "todo-format", "# TODO(alice): x\n# TODO #12: y\n", "rules:\n  todo-format: {pattern: '^TODO #[0-9]+:'}\n"); got != "1:(top level)" {
		t.Errorf("custom pattern: %q", got)
	}
}

func TestAliasInScript(t *testing.T) {
	runCases(t, "alias-in-script", "", []ruleCase{
		{"alias", "alias ll='ls -l'\n", "1:(top level)"},
		{"in a function", "f() {\n  alias g=\"git status\"\n}\n", "2:f"},
		{"listing aliases is not defining", "alias\nalias ll\nunalias ll\n", ""},
		{"alias in a string", "echo \"alias x=y\"\n", ""},
	})
	fs, _ := findingsOf(t, "alias-in-script", "alias ll='ls -l'\n", "")
	if f := fs[0]; f.Message != "alias ll: a script does not expand aliases by default; define a function" {
		t.Errorf("finding = %+v", f)
	}
}

func TestStringAsArray(t *testing.T) {
	runCases(t, "string-as-array", "", []ruleCase{
		{"options in a string", "opts=\"-a -v --delete\"\nrsync $opts src dst\n", "2:(top level)"},
		{"local", "f() {\n  local flags='-x -e'\n  bash ${flags} script.sh\n}\n", "3:f"},
		{"quoted expansion is one word", "opts=\"-a -v\"\nrsync \"$opts\" src dst\n", ""},
		{"no option", "hosts=\"web1 web2\"\nping $hosts\n", ""},
		{"single word", "opt=-v\nrsync $opt src\n", ""},
		{"array", "opts=(-a -v)\nrsync \"${opts[@]}\" src\n", ""},
		{"expansion with an operator", "opts=\"-a -v\"\nrsync ${opts:-} src\n", ""},
		{"value from elsewhere", "opts=\"$1 -v\"\nrsync $opts src\n", ""},
		{"as the command", "cmd=\"ls -l\"\n$cmd\n", "2:(top level)"},
	})
	if fs, _ := findingsOf(t, "string-as-array", "cmd=\"ls -l\"\n$cmd /srv\n", ""); fs[0].Message != "$cmd splits a string into a command and its options: make it an array, cmd=(…), and run \"${cmd[@]}\"" {
		t.Errorf("command message = %q", fs[0].Message)
	}
	fs, _ := findingsOf(t, "string-as-array", "opts=\"-a -v\"\nrsync $opts src\n", "")
	if f := fs[0]; f.Col != 7 || f.Message != "$opts splits a string of options into words: make it an array, opts=(…), and pass \"${opts[@]}\"" {
		t.Errorf("finding = %+v", f)
	}
}

func TestDuplicatedString(t *testing.T) {
	runCases(t, "duplicated-string", "", []ruleCase{
		{"three times", "cp a /srv/app/current\nls /srv/app/current\nrm /srv/app/current\n", "3:(top level)"},
		{"command names are not strings", "journalctl_tail a\njournalctl_tail b\njournalctl_tail c\n", ""},
		{"twice is the max", "cp a /srv/app/current\nls /srv/app/current\n", ""},
		{"every occurrence after the max", "f() {\n  x=/srv/app/current\n  ls \"/srv/app/current\"\n  rm '/srv/app/current'\n  cd /srv/app/current\n}\n", "4:f 5:f"},
		{"short strings", "git checkout main\ngit checkout main\ngit checkout main\n", ""},
		{"options", "git log --no-pager\ngit log --no-pager\ngit log --no-pager\n", ""},
		{"URLs are hardcoded-uri's", "curl https://example.com/a\ncurl https://example.com/a\ncurl https://example.com/a\n", ""},
		{"strings with expansions", "ls \"$HOME/projects\"\nls \"$HOME/projects\"\nls \"$HOME/projects\"\n", ""},
		{"heredoc bodies", "cat <<EOF\n/srv/app/current\n/srv/app/current\n/srv/app/current\nEOF\n", ""},
		{"redirection targets count", "echo a >> /var/log/app.log\necho b >> /var/log/app.log\necho c >> /var/log/app.log\n", "3:(top level)"},
	})
	fs, _ := findingsOf(t, "duplicated-string", "cp a /srv/app/current\nls /srv/app/current\nrm /srv/app/current\n", "")
	if f := fs[0]; f.Value != 3 || f.Max != 2 || f.Col != 4 || f.Message != "\"/srv/app/current\" is written 3 times (first on line 1): make it a constant (max 2)" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := findingsOf(t, "duplicated-string", "cp a /srv/app/current\nls /srv/app/current\nrm /srv/app/current\n", "rules:\n  duplicated-string: {max: 3}\n"); got != "" {
		t.Errorf("max 3: %q", got)
	}
}

func TestMagicNumber(t *testing.T) {
	runCases(t, "magic-number", "", []ruleCase{
		{"arithmetic comparison", "(( tries > 5 ))\n", "1:(top level)"},
		{"small numbers", "(( i += 1 ))\n(( n % 2 == 0 ))\n(( x > -1 ))\n", ""},
		{"named by an assignment", "(( max = 30 ))\nlet limit=40\n", ""},
		{"computed", "echo $(( secs / 60 ))\nlet n=x*8\n", "1:(top level) 2:(top level)"},
		{"quoted let", "let 'n = x * 8'\nlet \"m = y + 9\" \"k = 5\"\nlet \"$v\"\n", "1:(top level) 2:(top level)"},
		{"c-style loop", "for ((i = 0; i < 10; i++)); do :; done\n", "1:(top level)"},
		{"test comparison", "[[ $n -ge 30 ]]\n[ \"$n\" -lt 7 ]\ntest $n -eq 9\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"string comparison is no number", "[[ $v == 42 ]]\n", ""},
		{"argument count", "[[ $# -ge 3 ]]\n[ \"$#\" -eq 4 ]\n", ""},
		{"exit status", "[ \"$?\" -eq \"5\" ]\n[[ $? -ge 128 ]]\n(( $? == 3 ))\n", ""},
		{"commands and statuses", "sleep 5\nexit 3\nhead -n 20 f\n", ""},
		{"array index", "echo \"${a[3]}\"\na[4]=x\n", ""},
		{"constants", "readonly MAX=30\n(( n > MAX ))\n", ""},
	})
	fs, _ := findingsOf(t, "magic-number", "(( tries > 5 ))\n", "")
	if f := fs[0]; f.Severity != "note" || f.Col != 12 || f.Message != "5 is a magic number: name it with a readonly constant" {
		t.Errorf("finding = %+v", f)
	}
}

// conventionsRunFile writes one script with a file mode, runs only rule on
// it and returns the findings as "line:function".
func conventionsRunFile(t *testing.T, rule, name, content string, mode os.FileMode) string {
	t.Helper()
	project(t, map[string]string{name: content})
	if err := os.Chmod(name, mode); err != nil {
		t.Fatal(err)
	}
	r, err := Run(Options{Config: cfgWith(t, "shellcheck: {enabled: never}\n"), Paths: []string{name}, Only: []string{rule}})
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, f := range r.New {
		parts = append(parts, fmt.Sprintf("%d:%s:%s", f.Line, f.Function, f.Message))
	}
	return strings.Join(parts, " ")
}

func TestFileExtension(t *testing.T) {
	if got := conventionsRunFile(t, "file-extension", "deploy.sh", "#!/bin/bash\necho hi\n", 0o755); got != "1::deploy.sh is an executable with an extension: name it deploy, and keep .sh for libraries" {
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
		if got := conventionsRunFile(t, "file-extension", tc.name, "#!/bin/bash\necho hi\n", tc.mode); got != tc.want {
			t.Errorf("%s %o: %q, want %q", tc.name, tc.mode, got, tc.want)
		}
	}
}

func TestSetuid(t *testing.T) {
	if got := conventionsRunFile(t, "setuid", "run", "#!/bin/bash\necho hi\n", 0o755|os.ModeSetuid); got != "1::script has the setuid bit: most kernels ignore it on scripts, and where honoured a script cannot use it safely; use sudo with a rule for this command" {
		t.Errorf("setuid: %q", got)
	}
	if got := conventionsRunFile(t, "setuid", "run", "#!/bin/bash\n", 0o755|os.ModeSetuid|os.ModeSetgid); !strings.Contains(got, "has the setuid and setgid bits: most kernels ignore them") {
		t.Errorf("both: %q", got)
	}
	if got := conventionsRunFile(t, "setuid", "run", "#!/bin/bash\n", 0o755|os.ModeSetgid); !strings.Contains(got, "has the setgid bit") {
		t.Errorf("setgid: %q", got)
	}
	if got := conventionsRunFile(t, "setuid", "run", "#!/bin/bash\n", 0o755); got != "" {
		t.Errorf("plain: %q", got)
	}
	if rule, _ := Lookup("setuid"); rule.Severity != "error" {
		t.Errorf("severity = %s", rule.Severity)
	}
}

func TestShebangStyle(t *testing.T) {
	_, got := projectFindingsOf(t, "shebang-style", map[string]string{
		"a.sh": "#!/usr/bin/env bash\necho a\n",
		"b.sh": "#!/usr/bin/env bash\necho b\n",
		"c.sh": "#!/bin/bash\necho c\n",
	}, "")
	if got != "c.sh:1:" {
		t.Errorf("findings = %q", got)
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"options do not count", map[string]string{"a.sh": "#!/bin/bash -e\n", "b.sh": "#!/bin/bash\n"}, ""},
		{"sh and bash apart", map[string]string{"a.sh": "#!/bin/sh\n", "b.sh": "#!/usr/bin/env bash\n", "c.sh": "#!/usr/bin/env bash\n"}, ""},
		{"env -S", map[string]string{"a.sh": "#!/usr/bin/env -S bash -eu\n", "b.sh": "#!/usr/bin/env bash\n", "c.sh": "#!/bin/bash\n"}, "c.sh:1:"},
		{"tie: the first script wins", map[string]string{"a.sh": "#!/bin/bash\n", "b.sh": "#!/usr/bin/env bash\n"}, "b.sh:1:"},
		{"libraries have none", map[string]string{"a.sh": "#!/bin/bash\n", "lib.sh": "f() { :; }\n"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := projectFindingsOf(t, "shebang-style", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
	fs, _ := projectFindingsOf(t, "shebang-style", map[string]string{"a.sh": "#!/usr/bin/env bash\n", "b.sh": "#!/usr/bin/env bash\n", "c.sh": "#!/bin/bash\n"}, "")
	if f := fs[0]; f.Severity != "note" || f.Message != "#!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (2 of 3): use one" {
		t.Errorf("finding = %+v", f)
	}
}

func TestConstantNaming(t *testing.T) {
	runCases(t, "constant-naming", "", []ruleCase{
		{"lowercase readonly", "readonly max_tries=3\n", "1:(top level)"},
		{"uppercase", "readonly MAX_TRIES=3\nexport APP_HOME=/srv\ndeclare -r X=1\ndeclare -x Y=2\n", ""},
		{"export", "export appHome=/srv\n", "1:(top level)"},
		{"declare -r and -x", "declare -r maxTries=3\ntypeset -x appHome\ndeclare -ri n=1\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"plain declare is no constant", "declare counter=0\n", ""},
		{"local -r is a local constant", "f() {\n  local -r max=3\n  declare -r limit=2\n}\n", ""},
		{"readonly in a function is global", "f() {\n  readonly maxTries=3\n  export outDir\n  declare -gr seenCount=1\n}\n", "2:f 3:f 4:f"},
		{"each name", "readonly A=1 b=2 C=3\n", "1:(top level)"},
		{"export -f exports a function", "my_func() { :; }\nexport -f my_func\nreadonly -f my_func\n", ""},
	})
	fs, _ := findingsOf(t, "constant-naming", "readonly max_tries=3\n", "")
	if f := fs[0]; f.Col != 10 || f.Message != "constant name max_tries does not match ^[A-Z_][A-Z0-9_]*$" {
		t.Errorf("finding = %+v", f)
	}
}
