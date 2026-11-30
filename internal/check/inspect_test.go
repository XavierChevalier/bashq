package check

import (
	"fmt"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/metrics"
)

// findingsOf runs only rule on one script, with an optional configuration,
// and returns its findings as "line:function" (":" alone for a file-level
// finding), space-separated.
func findingsOf(t *testing.T, rule, script, yaml string) ([]Finding, string) {
	t.Helper()
	project(t, map[string]string{"a.sh": script})
	cfg := cfgWith(t, yaml+"shellcheck: {enabled: never}\n")
	r, err := Run(Options{Config: cfg, Paths: []string{"a.sh"}, Only: []string{rule}})
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	var out []Finding
	for _, f := range r.New {
		if f.Rule != rule {
			t.Errorf("%s: unexpected %s finding: %s", rule, f.Rule, f.Message)
			continue
		}
		out = append(out, f)
		parts = append(parts, fmt.Sprintf("%d:%s", f.Line, f.Function))
	}
	return out, strings.Join(parts, " ")
}

type ruleCase struct {
	name   string
	script string
	want   string // "line:function …", "" for none
}

func runCases(t *testing.T, rule, yaml string, cases []ruleCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := findingsOf(t, rule, tc.script, yaml); got != tc.want {
				t.Errorf("%s findings = %q, want %q\n%s", rule, got, tc.want, tc.script)
			}
		})
	}
}

func TestTopLevelComplexity(t *testing.T) {
	script := "for f in *; do\n  if [[ -f $f ]]; then\n    if [[ -s $f ]]; then echo \"$f\"; fi\n  fi\ndone\n"
	fs, got := findingsOf(t, "cognitive-complexity", script, "rules:\n  cognitive-complexity: {max: 5}\n")
	if got != "1:(top level)" || fs[0].Value != 6 || fs[0].Message != "(top level) has a cognitive complexity of 6 (max 5)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := findingsOf(t, "cyclomatic-complexity", script, "rules:\n  cyclomatic-complexity: {enabled: true, max: 3}\n"); got != "1:(top level)" {
		t.Errorf("cyclomatic: findings = %q", got)
	}
	// The line is the first structure that costs something.
	if _, got := findingsOf(t, "cognitive-complexity", "echo start\n"+script, "rules:\n  cognitive-complexity: {max: 5}\n"); got != "2:(top level)" {
		t.Errorf("findings = %q, want the line of the first increment", got)
	}
	// The top level has no function-length: file-length covers it.
	long := strings.Repeat("echo x\n", 100)
	if _, got := findingsOf(t, "function-length", long, ""); got != "" {
		t.Errorf("function-length on the top level: %q", got)
	}
}

func TestMissingLocal(t *testing.T) {
	runCases(t, "missing-local", "", []ruleCase{
		{"plain assignment", "f() {\n  count=0\n}\n", "2:f"},
		{"declared local", "f() {\n  local count\n  count=0\n}\n", ""},
		{"declared after: still declared", "f() {\n  count=0\n  local count\n}\n", ""},
		{"local with a value", "f() {\n  local count=0\n  count=1\n}\n", ""},
		{"declare and typeset are local", "f() {\n  declare a=1\n  typeset b=2\n  a=3 b=4\n}\n", ""},
		{"declare -g is global on purpose", "f() {\n  declare -g seen=1\n  seen=2\n}\n", ""},
		{"export and readonly are global on purpose", "f() {\n  export path_x=1\n  readonly mode=2\n}\n", ""},
		{"uppercase is a global by convention", "f() {\n  RESULT=1\n  IFS=,\n}\n", ""},
		{"prefix assignment lasts one command", "f() {\n  IFS=, read_it\n  lang=C sort\n}\n", ""},
		{"for loop variable", "f() {\n  for host in a b; do :; done\n}\n", "2:f"},
		{"select variable", "f() {\n  select opt in a b; do :; done\n}\n", "2:f"},
		{"read variables", "f() {\n  read -r first rest\n}\n", "2:f 2:f"},
		{"read options with values", "f() {\n  read -r -p 'name? ' -t 5 answer\n}\n", "2:f"},
		{"read -a array", "f() {\n  read -ra parts\n}\n", "2:f"},
		{"read without a name sets REPLY", "f() {\n  read -r\n}\n", ""},
		{"mapfile", "f() {\n  mapfile -t lines < file\n}\n", "2:f"},
		{"readarray with a delimiter", "f() {\n  readarray -d , -t fields\n}\n", "2:f"},
		{"printf -v", "f() {\n  printf -v out '%s' x\n}\n", "2:f"},
		{"getopts", "f() {\n  while getopts 'ab:' opt; do :; done\n}\n", "2:f"},
		{"arithmetic assignment", "f() {\n  (( total += 2 ))\n}\n", "2:f"},
		{"arithmetic increment", "f() {\n  (( i++ ))\n}\n", "2:f"},
		{"c-style for", "f() {\n  for ((i = 0; i < 3; i++)); do :; done\n}\n", "2:f"},
		{"let", "f() {\n  let n=1\n}\n", "2:f"},
		{"arithmetic expansion", "f() {\n  echo $(( n = 1 ))\n}\n", "2:f"},
		{"comparison is no assignment", "f() {\n  local n=1\n  (( n > 0 && m == 2 ))\n}\n", ""},
		{"array element", "f() {\n  arr[0]=1\n}\n", "2:f"},
		{"append", "f() {\n  list+=(x)\n}\n", "2:f"},
		{"reported once per name", "f() {\n  n=1\n  n=2\n}\n", "2:f"},
		{"subshell: nothing leaks", "f() {\n  ( n=1 )\n  x=$(y=2; echo $y)\n}\n", "3:f"},
		{"nested function is its own scope", "f() {\n  local a=1\n  g() {\n    a=2\n  }\n}\n", "4:g"},
		{"outer assignment, inner local", "f() {\n  b=1\n  g() { local b=2; }\n}\n", "2:f"},
		{"top level is global anyway", "n=1\nfor x in a; do :; done\n", ""},
		{"mixed case is reported", "f() {\n  myVar=1\n}\n", "2:f"},
	})
	fs, _ := findingsOf(t, "missing-local", "f() {\n  count=0\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Message != "count is assigned without local: it leaks out of f" || f.Severity != "warning" {
		t.Errorf("finding = %+v", f)
	}
}

func TestStrictMode(t *testing.T) {
	runCases(t, "strict-mode", "", []ruleCase{
		{"set -euo pipefail", "#!/bin/bash\nset -euo pipefail\n", ""},
		{"separate flags", "#!/usr/bin/env bash\nset -e -u -o pipefail\n", ""},
		{"long names", "#!/usr/bin/env bash\nset -o errexit -o nounset -o pipefail\n", ""},
		{"split over two sets", "#!/bin/bash\nset -eu\nset -o pipefail\n", ""},
		{"with -E and -x", "#!/bin/bash\nset -Eeuxo pipefail\n", ""},
		{"in the shebang", "#!/bin/bash -eu\nset -o pipefail\n", ""},
		{"env -S shebang", "#!/usr/bin/env -S bash -euo pipefail\necho hi\n", ""},
		{"nothing", "#!/bin/bash\necho hi\n", "1:"},
		{"set -e alone", "#!/bin/bash\nset -e\n", "1:"},
		{"turned off again", "#!/bin/bash\nset -euo pipefail\nset +u\n", "1:"},
		{"sh needs no pipefail", "#!/bin/sh\nset -eu\n", ""},
		{"sh without -u", "#!/bin/sh\nset -e\n", "1:"},
		{"inside a function does not count", "#!/bin/bash\nmain() {\n  set -euo pipefail\n}\nmain\n", "1:"},
		{"a library has no shebang", "f() { :; }\n", ""},
	})
	fs, _ := findingsOf(t, "strict-mode", "#!/bin/bash\nset -e\n", "")
	if f := fs[0]; f.Function != "" || f.Message != "script does not set nounset, pipefail: an error does not stop it; start it with set -euo pipefail" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = findingsOf(t, "strict-mode", "#!/bin/sh\necho\n", "")
	if !strings.HasSuffix(fs[0].Message, "set errexit, nounset: an error does not stop it; start it with set -eu") {
		t.Errorf("sh message = %q", fs[0].Message)
	}
}

func TestConditionComplexity(t *testing.T) {
	runCases(t, "condition-complexity", "", []ruleCase{
		{"three is the max", "if [[ a && b || c && d ]]; then :; fi\n", ""},
		{"four in a test", "if [[ a && b || c && d || e ]]; then :; fi\n", "1:(top level)"},
		{"commands and tests add up", "f() {\n  if [[ a && b ]] && [[ c || d ]] && e; then :; fi\n}\n", "2:f"},
		{"each test counted once", "if [[ a && b ]]; then :; fi\n[[ a && b && c ]]\n", ""},
		{"standalone test", "[[ a && b || c && d || e ]] && echo\n", "1:(top level)"},
		{"arithmetic", "(( a && b || c && d || e ))\n", "1:(top level)"},
		{"while condition", "while [[ a && b ]] && (( c || d )) && e; do :; done\n", "1:(top level)"},
		{"elif counted on its own", "if a && b; then :; elif a && b && c && d && e; then :; fi\n", "1:(top level)"},
		{"[ -a -o ]", "if [ a -a b -o c -a d -o e ]; then :; fi\n", "1:(top level)"},
		{"parentheses", "[[ ( a && b ) || ( c && ( d || e ) ) ]]\n", "1:(top level)"},
		{"chained commands are no condition", "a && b && c && d && e && f\n", ""},
	})
	fs, _ := findingsOf(t, "condition-complexity", "f() {\n  if [[ a && b || c && d || e ]]; then :; fi\n}\n", "")
	if f := fs[0]; f.Value != 4 || f.Max != 3 || f.Col != 3 || f.Message != "condition has 4 logical operators (max 3)" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := findingsOf(t, "condition-complexity", "[[ a && b ]]\n", "rules:\n  condition-complexity: {max: 0}\n"); got != "" {
		t.Errorf("max 0 keeps the default: %q", got)
	}
	if _, got := findingsOf(t, "condition-complexity", "[[ a && b ]]\n", "rules:\n  condition-complexity: {max: 1}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
	if _, got := findingsOf(t, "condition-complexity", "[[ a && b || c ]]\n", "rules:\n  condition-complexity: {max: 1}\n"); got != "1:(top level)" {
		t.Errorf("over a configured max: %q", got)
	}
}

func TestFunctionParameters(t *testing.T) {
	runCases(t, "function-parameters", "", []ruleCase{
		{"five is the max", "f() {\n  echo \"$1 $2 $3 $4 $5\"\n}\n", ""},
		{"six", "f() {\n  echo \"$1\" \"${6}\"\n}\n", "1:f"},
		{"braces past nine", "f() {\n  echo \"${12}\"\n}\n", "1:f"},
		{"in a command substitution", "f() {\n  x=$(echo \"$7\")\n}\n", "1:f"},
		{"$0, $@, $# are not parameters", "f() {\n  echo \"$0\" \"$@\" \"$#\"\n}\n", ""},
		{"nested function counts for itself", "f() {\n  g() { echo \"$9\"; }\n  echo \"$1\"\n}\n", "2:g"},
		{"top level reads the script's arguments", "echo \"$9\"\n", ""},
	})
	fs, _ := findingsOf(t, "function-parameters", "f() {\n  echo \"$7\"\n}\n", "")
	if f := fs[0]; f.Value != 7 || f.EndLine != 3 || f.Message != "f takes 7 positional parameters (max 5)" {
		t.Errorf("finding = %+v", f)
	}
}

func TestFunctionsPerFile(t *testing.T) {
	var many strings.Builder
	for i := range 31 {
		fmt.Fprintf(&many, "f%d() { :; }\n", i)
	}
	fs, got := findingsOf(t, "functions-per-file", many.String(), "")
	if got != "1:" || fs[0].Value != 31 || fs[0].Message != "file defines 31 functions (max 30)" {
		t.Errorf("findings = %q %+v", got, fs)
	}
	if _, got := findingsOf(t, "functions-per-file", many.String(), "rules:\n  functions-per-file: {max: 31}\n"); got != "" {
		t.Errorf("at the max: %q", got)
	}
}

func TestFunctionNaming(t *testing.T) {
	runCases(t, "function-naming", "", []ruleCase{
		{"snake case", "do_it() { :; }\n_private() { :; }\nv2() { :; }\n", ""},
		{"namespace", "deploy::main() { :; }\nlib::sub::run_all() { :; }\n", ""},
		{"camel case", "doIt() { :; }\n", "1:doIt"},
		{"dashes", "do-it() { :; }\n", "1:do-it"},
		{"function keyword", "function DoIt { :; }\n", "1:DoIt"},
		{"dots", "lib.run() { :; }\n", "1:lib.run"},
	})
	fs, _ := findingsOf(t, "function-naming", "doIt() { :; }\n", "")
	if fs[0].Message != "function name doIt does not match ^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$" {
		t.Errorf("message = %q", fs[0].Message)
	}
	if _, got := findingsOf(t, "function-naming", "doIt() { :; }\ndo_it() { :; }\n", "rules:\n  function-naming: {pattern: '^[a-z][A-Za-z]*$'}\n"); got != "2:do_it" {
		t.Errorf("custom pattern: %q", got)
	}
	for _, bad := range []string{"rules:\n  function-naming: {pattern: '('}\n", "rules:\n  file-length: {pattern: 'x'}\n"} {
		if _, err := Resolve(cfgWith(t, bad)); err == nil {
			t.Errorf("%q: want an error", bad)
		}
	}
}

func TestFunctionComment(t *testing.T) {
	long := func(header string) string {
		return header + "f() {\n" + strings.Repeat("  echo x\n", 20) + "}\n"
	}
	runCases(t, "function-comment", "", []ruleCase{
		{"short function needs none", "f() {\n  echo x\n}\n", ""},
		{"long without comment", long(""), "1:f"},
		{"long with a comment", long("# Prints x twenty times.\n"), ""},
		{"multi-line comment", long("# Prints x.\n# Twenty times.\n"), ""},
		{"blank line in between", long("# Prints x.\n\n"), "3:f"},
		{"directive alone is no comment", long("# shellcheck disable=SC2034\n"), "2:f"},
		{"comment above a directive", long("# Prints x.\n# shellcheck disable=SC2034\n"), ""},
		{"trailing comment of the previous line", long("echo hi # done\n"), "2:f"},
	})
	fs, _ := findingsOf(t, "function-comment", long(""), "")
	if f := fs[0]; f.Value != 22 || f.Max != 20 || !strings.HasPrefix(f.Message, "f is 22 lines long and has no comment above it") {
		t.Errorf("finding = %+v", f)
	}
	if _, got := findingsOf(t, "function-comment", "f() {\n  echo x\n}\n", "rules:\n  function-comment: {max: 2}\n"); got != "1:f" {
		t.Errorf("max 2: %q", got)
	}
}

func TestCommentedCode(t *testing.T) {
	runCases(t, "commented-code", "", []ruleCase{
		{"prose", "# Deploys the app to every host.\n# Retries three times, then gives up\necho hi\n", ""},
		{"prose starting with a command", "# cd into the build directory and make it\n# test the result\necho hi\n", ""},
		{"usage line", "# usage: deploy.sh [-n] <version> <host>...\necho hi\n", ""},
		{"placeholders", "# Points the symlink of <host> to <version> and restarts it.\necho hi\n", ""},
		{"assignment", "# retries=3\necho hi\n", "1:(top level)"},
		{"command with option", "# rm -rf \"$build\"\necho hi\n", "1:(top level)"},
		{"command with expansion", "f() {\n  # echo \"$x\"\n  :\n}\n", "2:f"},
		{"pipe", "# grep foo file | wc -l\necho hi\n", "1:(top level)"},
		{"if opening line", "# if [[ -n $x ]]; then\n#   echo yes\n# fi\necho hi\n", "1:(top level)"},
		{"keyword alone", "# done\necho hi\n", "1:(top level)"},
		{"function header", "# old_main() {\necho hi\n", "1:(top level)"},
		{"test clause", "# [[ -f $f ]] || exit 1\necho hi\n", "1:(top level)"},
		{"call to a function of the file", "run() { :; }\n# run --fast\necho hi\n", "2:(top level)"},
		{"one finding per block", "# x=1\n# y=2\n\n# z=3\necho hi\n", "1:(top level) 4:(top level)"},
		{"shebang and directives", "#!/bin/bash\n# shellcheck disable=SC2034\necho hi\n", ""},
		{"trailing comment", "echo hi # x=1\n", ""},
		{"export of a value", "# export PATH=/opt/bin:$PATH\necho hi\n", "1:(top level)"},
		{"export the variables (prose)", "# export the variables\necho hi\n", ""},
		{"prose starting with a variable", "# $status is empty: exit now, ignore 'false'\necho hi\n", ""},
		{"variable as a command, with an option", "# $COMPRESS -9 < in > out\necho hi\n", "1:(top level)"},
		{"prose in parentheses", "# (along with a warning, see the manual)\necho hi\n", ""},
		{"subshell of code", "# (cd build && make)\necho hi\n", "1:(top level)"},
		{"table with pipes", "#   string   | *_result  | *_unquoted\necho hi\n", ""},
		{"pipe of known commands", "# cat file | sort\necho hi\n", "1:(top level)"},
		{"list of known commands", "# make && make install\necho hi\n", "1:(top level)"},
		{"single quotes are prose", "# set 'name' to a colon delimited list\necho hi\n", ""},
		{"double-quoted string", "#echo \"Done\"\necho hi\n", "1:(top level)"},
	})
}

func TestTodoComment(t *testing.T) {
	// Off by default.
	if _, got := findingsOf(t, "todo-comment", "# TODO: retry\necho hi\n", ""); got != "1:(top level)" {
		t.Errorf("--rule runs it: %q", got)
	}
	project(t, map[string]string{"a.sh": "# TODO: retry\necho hi\n"})
	r, _ := Run(Options{Config: cfgWith(t, "shellcheck: {enabled: never}\n"), Paths: []string{"a.sh"}})
	for _, f := range r.New {
		if f.Rule == "todo-comment" {
			t.Errorf("off by default: %s", rules(r.New))
		}
	}
	runCases(t, "todo-comment", "", []ruleCase{
		{"every marker", "# TODO a\n# FIXME b\n# XXX c\n# HACK d\necho hi\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level)"},
		{"trailing comment", "f() {\n  echo hi # FIXME: quote it\n}\n", "2:f"},
		{"in a word or a string", "# TODOS and todo are fine\necho 'TODO'\n", ""},
	})
	fs, _ := findingsOf(t, "todo-comment", "# FIXME: x\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "FIXME comment: finish the work, or track it in an issue" {
		t.Errorf("finding = %+v", f)
	}
}

func TestDynamicCode(t *testing.T) {
	runCases(t, "dynamic-code", "", []ruleCase{
		{"eval of a variable", "eval \"$cmd\"\n", "1:(top level)"},
		{"eval of a substitution", "f() {\n  eval \"$(ssh-agent -s)\"\n}\n", "2:f"},
		{"eval of a literal", "eval 'echo hi'\n", ""},
		{"bash -c of a variable", "bash -c \"$script\"\n", "1:(top level)"},
		{"sh -ec", "sh -ec \"cd $dir && make\"\n", "1:(top level)"},
		{"sudo bash -c", "sudo -u app bash -c \"$cmd\"\n", "1:(top level)"},
		{"bash -c of a literal with arguments", "bash -c 'echo \"$1\"' _ \"$value\"\n", ""},
		{"bash running a file", "bash \"$script\"\n", ""},
		{"eval in a string is text", "echo 'eval $x'\n", ""},
	})
}

func TestRemoteCode(t *testing.T) {
	runCases(t, "remote-code", "", []ruleCase{
		{"curl | bash", "curl -fsSL https://x.sh | bash\n", "1:(top level)"},
		{"wget | sudo sh", "f() {\n  wget -qO- https://x.sh | sudo -E sh -s -- --yes\n}\n", "2:f"},
		{"through another stage", "curl -s https://x | tee log | bash\n", "1:(top level)"},
		{"python from stdin", "curl -s https://x.py | python3 -\n", "1:(top level)"},
		{"bash <(curl)", "bash <(curl -s https://x.sh)\n", "1:(top level)"},
		{"source <(curl)", "source <(curl -s https://x.sh)\n. <(wget -qO- https://y.sh)\n", "1:(top level) 2:(top level)"},
		{"eval $(curl)", "eval \"$(curl -s https://x.sh)\"\n", "1:(top level)"},
		{"bash -c $(curl)", "bash -c \"$(curl -fsSL https://x.sh)\"\n", "1:(top level)"},
		{"bash < <(curl)", "bash < <(curl -s https://x.sh)\n", "1:(top level)"},
		{"curl to a file", "curl -fsSLo install.sh https://x.sh\nbash install.sh\n", ""},
		{"curl | jq", "curl -s https://api | jq .name\n", ""},
		{"curl | python -m json.tool", "curl -s https://api | python3 -m json.tool\n", ""},
		{"bash -c reading stdin is no code", "curl -s https://x | bash -c 'wc -l'\n", ""},
		{"cat | bash", "cat local.sh | bash\n", ""},
	})
	fs, _ := findingsOf(t, "remote-code", "curl https://x | bash\n", "")
	if fs[0].Severity != "error" {
		t.Errorf("severity = %s", fs[0].Severity)
	}
}

func TestHardcodedTmp(t *testing.T) {
	runCases(t, "hardcoded-tmp", "", []ruleCase{
		{"redirection", "echo x > /tmp/out.log\n", "1:(top level)"},
		{"assignment", "f() {\n  local log=/tmp/app-$$.log\n}\n", "2:f"},
		{"argument", "rm -f \"/var/tmp/lock\"\n", "1:(top level)"},
		{"dev shm", "cp a /dev/shm/a\n", "1:(top level)"},
		{"mktemp template", "mktemp /tmp/app.XXXXXX\nmktemp -p /tmp\n", ""},
		{"the directory itself", "cd /tmp\nTMPDIR=/tmp\n", ""},
		{"default of an expansion", "dir=\"${TMPDIR:-/tmp/app}\"\n", ""},
		{"from a variable", "echo x > \"$tmp/out\"\n", ""},
		{"heredoc body is text", "cat <<EOF\nwrite to /tmp/x\nEOF\n", ""},
		{"elsewhere in the path", "cp a /srv/tmp/a\n", ""},
	})
	fs, _ := findingsOf(t, "hardcoded-tmp", "echo x > /tmp/out.log\n", "")
	if f := fs[0]; f.Col != 10 || f.Message != "/tmp/out.log is a fixed path in /tmp, where any user can create it first: make it with mktemp" {
		t.Errorf("finding = %+v", f)
	}
}

func TestHardcodedSecret(t *testing.T) {
	runCases(t, "hardcoded-secret", "", []ruleCase{
		{"password variable", "DB_PASSWORD=hunter2\n", "1:(top level)"},
		{"token in a local", "f() {\n  local api_token='abc123'\n}\n", "2:f"},
		{"export", "export GITHUB_TOKEN=\"abc\"\n", "1:(top level)"},
		{"api key", "API_KEY=abc\napikey=def\n", "1:(top level) 2:(top level)"},
		{"from the environment", "DB_PASSWORD=\"${DB_PASSWORD:?}\"\nTOKEN=$(vault read x)\n", ""},
		{"empty", "PASSWORD=\n", ""},
		{"not a secret name", "TOKEN_FILE=/run/token\nPASSWORD_URL=https://x\nPWD=/srv\n", ""},
		{"passwd is the file", "cat_passwd='getent passwd'\n", ""},
		{"option", "mysql --password=hunter2 db\n", "1:(top level)"},
		{"option from a variable", "mysql --password=\"$pw\" db\n", ""},
		{"aws key anywhere", "aws configure set key AKIAIOSFODNN7EXAMPLE\n", "1:(top level)"},
		{"github token in a heredoc", "cat <<EOF\ntoken: ghp_" + strings.Repeat("a", 36) + "\nEOF\n", "2:(top level)"},
		{"private key", "echo '-----BEGIN RSA PRIVATE KEY-----'\n", "1:(top level)"},
		{"password in a URL", "git clone https://bob:s3cret@git.example.com/r.git\n", "1:(top level)"},
		{"user without password in a URL", "git clone https://bob@git.example.com/r.git\n", ""},
		{"URL with a variable", "curl \"https://bob:${pw}@x\"\n", ""},
		{"in a comment", "# key: AKIAIOSFODNN7EXAMPLE\n", "1:(top level)"},
		{"one per line", "PASSWORD=AKIAIOSFODNN7EXAMPLE\n", "1:(top level)"},
	})
	fs, _ := findingsOf(t, "hardcoded-secret", "DB_PASSWORD=hunter2\n", "")
	if f := fs[0]; f.Severity != "error" || f.Message != "DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store" {
		t.Errorf("finding = %+v", f)
	}
}

// TestNewRulesInTheBaseline checks that the new count rules work with a
// baseline like the others: tolerated per function, stale when fixed.
func TestNewRulesInTheBaseline(t *testing.T) {
	project(t, map[string]string{"a.sh": "#!/bin/bash\nf() {\n  n=1\n  eval \"$x\"\n}\n"})
	cfg := cfgWith(t, "shellcheck: {enabled: never}\n")
	r, err := Run(Options{Config: cfg, Paths: []string{"a.sh"}, Only: []string{"strict-mode", "missing-local", "dynamic-code"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := rules(r.New); got != "strict-mode@a.sh: missing-local@a.sh:f dynamic-code@a.sh:f" {
		t.Fatalf("findings = %s", got)
	}
	b := NewBaseline(r.All)
	s, _ := Resolve(cfg)
	analysed := map[string]bool{"a.sh": true}
	if out := b.Apply(r.All, s, analysed, true); len(out.New) != 0 || out.Baselined != 3 {
		t.Errorf("baselined: %+v", out)
	}
	if out := b.Apply(r.All[1:], s, analysed, true); rules(out.New) != "baseline-stale@a.sh:" {
		t.Errorf("strict mode fixed: %s", rules(out.New))
	}
}

func TestCatalogIsConsistent(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Catalog {
		if seen[r.Name] {
			t.Errorf("%s: twice in the catalog", r.Name)
		}
		seen[r.Name] = true
		switch r.Severity {
		case "error", "warning", "note":
		default:
			t.Errorf("%s: severity %q", r.Name, r.Severity)
		}
		if r.Kind == Measure && r.DefaultMax == 0 {
			t.Errorf("%s: a measure rule needs a max", r.Name)
		}
	}
}

func FuzzInspect(f *testing.F) {
	for _, seed := range []string{
		"#!/bin/bash\nset -euo pipefail\nf() {\n  n=1\n  read -ra x\n  echo \"$7\"\n}\n",
		"# if [[ -n $x ]]; then\n# fi\nf() { :; }\n",
		"curl x | sudo -u a bash -s\nbash <(wget -O- y)\neval \"$z\"\n",
		"PASSWORD=x\ncat <<EOF\nAKIAIOSFODNN7EXAMPLE /tmp/x\nEOF\n",
		"if [ a -o b ] && [[ c || d ]]; then (( e && f )); fi\n",
		"#!\n# TODO\n",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		tree, err := metrics.Parse("fuzz.sh", []byte(src))
		if err != nil {
			return
		}
		file := metrics.Measure("fuzz.sh", []byte(src), tree)
		for _, c := range inspect(file, []byte(src), tree, nil) {
			if c.Line < 1 || c.Message == "" {
				t.Fatalf("candidate %+v", c)
			}
			if _, ok := Lookup(c.Rule); !ok {
				t.Fatalf("unknown rule %q", c.Rule)
			}
		}
	})
}
