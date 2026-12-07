package check

import "testing"

func TestLogicMessages(t *testing.T) {
	cases := []struct{ rule, script, want string }{
		{"shadowed-variable", "count=0\nbump() { count=1; }\nrun() {\n  local count\n  bump\n}\n", "local count in run hides the global count that bump uses: rename one of them"},
		{"read-without-ifs", "while read -r line; do :; done\n", "read trims the blanks around each line: write while IFS= read -r line"},
		{"boolean-literal", "v=true\nif $v; then :; fi\n", "$v runs its value as a command: test it with [[ $v == true ]]"},
		{"boolean-literal", "test false && a\n", "test false is always true: a non-empty string; run the command, or compare a variable with = false"},
		{"boolean-literal", "[ true ] && a\n", "[ true ] is always true: a non-empty string; run the command, or compare a variable with = true"},
		{"missing-double-dash", "grep \"$p\" f\n", "grep takes the pattern from an expansion: a value starting with - is read as an option; put -- before it"},
		{"infinite-recursion", "f() { f; }\n", "f calls itself on every path: it never stops; return before the call when the work is done"},
	}
	for _, tc := range cases {
		fs, _ := findingsOf(t, tc.rule, tc.script, "")
		if len(fs) != 1 || fs[0].Message != tc.want {
			t.Errorf("%s: findings = %+v, want one with %q", tc.rule, fs, tc.want)
		}
	}
}

func TestIdenticalBranches(t *testing.T) {
	runCases(t, "identical-branches", "", []ruleCase{
		{"if and else alike", "if a; then\n  echo x\nelse\n  echo x\nfi\n", "3:(top level)"},
		{"elif alike", "f() {\n  if a; then b; elif c; then d; elif e; then b; fi\n}\n", "2:f"},
		{"different bodies", "if a; then echo x; else echo y; fi\n", ""},
		{"layout and comments do not count", "if a; then\n  echo   \"x\"  # one\nelse\n  echo \"x\"\nfi\n", "3:(top level)"},
		{"case items alike", "case $1 in\n  a) echo x ;;\n  b) echo y ;;\n  c) echo x ;;\nesac\n", "4:(top level)"},
		{"empty case items are fallthrough markers", "case $1 in\n  a) ;;\n  b) ;;\nesac\n", ""},
	})
}

func TestDuplicateCondition(t *testing.T) {
	runCases(t, "duplicate-condition", "", []ruleCase{
		{"same test twice", "if [[ $a == x ]]; then b; elif [[ $a == y ]]; then c; elif [[ $a == x ]]; then d; fi\n", "1:(top level)"},
		{"on its own line", "f() {\n  if [ \"$1\" = a ]; then\n    b\n  elif [ \"$1\" = a ]; then\n    c\n  fi\n}\n", "4:f"},
		{"a command may answer differently", "if read -r x; then a; elif read -r x; then b; fi\n", ""},
		{"a substitution may differ", "if [[ $(date) == x ]]; then a; elif [[ $(date) == x ]]; then b; fi\n", ""},
		{"$RANDOM may differ, also bare in (( ))", "if (( RANDOM % 2 )); then a; elif (( RANDOM % 2 )); then b; fi\n", ""},
		{"an increment may differ", "if (( n++ == 1 )); then a; elif (( n++ == 1 )); then b; fi\n", ""},
		{"different tests", "if [[ $a == x ]]; then b; elif [[ $a == y ]]; then c; fi\n", ""},
		{"nested ifs are separate chains", "if [[ $a ]]; then if [[ $a ]]; then b; fi; fi\n", ""},
	})
}

func TestIdenticalOperands(t *testing.T) {
	runCases(t, "identical-operands", "", []ruleCase{
		{"comparison with itself", "[[ $a == $a ]]\n", "1:(top level)"},
		{"same test on both sides of &&", "f() {\n  [[ -n $x && -n $x ]] && echo\n}\n", "2:f"},
		{"[ and test", "[ \"$a\" = \"$a\" ]\ntest \"$b\" -eq \"$b\"\n[ \"$a\" = \"$b\" ]\n", "1:(top level) 2:(top level)"},
		{"arithmetic", "(( n - n ))\necho $(( a == a ))\n", "1:(top level) 2:(top level)"},
		{"tests joined by ||", "[[ -f $f ]] || [[ -f $f ]]\n", "1:(top level)"},
		{"commands may differ", "make || make\n", ""},
		{"different sides", "[[ $a == $b ]]\n(( a - b ))\n", ""},
		{"different unary tests", "[[ -t 0 && -t 1 ]]\n[[ $s == pass || -z $out ]]\n[[ $# -gt 0 && $1 != --* ]]\n", ""},
		{"different nested arithmetic", "(( (a + 1) - (b + 1) ))\n(( -a == -b ))\n", ""},
		{"same nested arithmetic", "(( (a + 1) - (a + 1) ))\n", "1:(top level)"},
		{"addition and product are fine", "(( a + a ))\n(( a * a ))\n", ""},
		{"random and substitutions differ", "(( RANDOM - RANDOM ))\n[[ $(date) == $(date) ]]\n", ""},
		{"two literals are constant-condition's", "if test yes = yes; then a; fi\n[[ x == x ]]\n", ""},
	})
}

func TestCollapsibleIf(t *testing.T) {
	runCases(t, "collapsible-if", "", []ruleCase{
		{"if holding only an if", "if a; then\n  if b; then\n    c\n  fi\nfi\n", "1:(top level)"},
		{"in a function, on one line", "f() {\n  if a; then if b; then c; fi; fi\n}\n", "2:f"},
		{"outer else", "if a; then if b; then c; fi; else d; fi\n", ""},
		{"inner else", "if a; then if b; then c; else d; fi; fi\n", ""},
		{"inner elif", "if a; then if b; then c; elif d; then e; fi; fi\n", ""},
		{"more in the body", "if a; then\n  x\n  if b; then c; fi\nfi\n", ""},
		{"elif holding an if is not collapsible", "if a; then b; elif c; then if d; then e; fi; fi\n", ""},
		{"redirected inner if", "if a; then if b; then c; fi >log; fi\n", ""},
	})
}

func TestCaseWithoutDefault(t *testing.T) {
	runCases(t, "case-without-default", "", []ruleCase{
		{"argument with no default", "case \"$1\" in\n  start) a ;;\n  stop) b ;;\nesac\n", "1:(top level)"},
		{"in a function, braced", "f() {\n  case ${2} in a) b ;; esac\n}\n", "2:f"},
		{"a loop over the arguments", "for a in \"$@\"; do case $a in -v) v=1 ;; esac; done\n", ""},
		{"with a default", "case $1 in a) b ;; *) usage ;; esac\n", ""},
		{"default not last", "case $1 in *) usage ;; a) b ;; esac\n", ""},
		{"default among patterns", "case $1 in a) b ;; c|*) d ;; esac\n", ""},
		{"a variable is not an argument", "case $mode in a) b ;; esac\n", ""},
		{"$0 is the script", "case $0 in *.sh) a ;; esac\n", ""},
		{"quoted star is literal", "case $1 in '*') a ;; esac\n", "1:(top level)"},
		{"the output of a command on the argument", "case $(kind \"$1\") in a) b ;; esac\ncase `echo \"$1\" | tr A-Z a-z` in c) d ;; esac\n", ""},
	})
}

func TestSelfAssignment(t *testing.T) {
	runCases(t, "self-assignment", "", []ruleCase{
		{"plain", "x=$x\n", "1:(top level)"},
		{"braced and quoted", "f() {\n  x=\"${x}\"\n  y=${y} z=\"$z\"\n}\n", "2:f 3:f 3:f"},
		{"default value", "x=${x:-d}\n", ""},
		{"other variable", "x=$y\n", ""},
		{"local copies into a new scope", "f() {\n  local x=$x\n}\nexport PATH=$PATH\n", ""},
		{"append", "x+=$x\n", ""},
		{"prefix of a command", "x=$x cmd\n", ""},
		{"more than the expansion", "x=\"$x/bin\"\n", ""},
	})
}

func TestBooleanLiteral(t *testing.T) {
	runCases(t, "boolean-literal", "", []ruleCase{
		{"[[ false ]] is true", "if [[ false ]]; then a; fi\n", "1:(top level)"},
		{"[ true ] and test false", "[ true ] && a\ntest false || b\n", "1:(top level) 2:(top level)"},
		{"flag run as a command", "verbose=false\nf() {\n  if $verbose; then echo; fi\n  \"${verbose}\" && echo\n}\n", "3:f 4:f"},
		{"comparison is the safe idiom", "verbose=false\n[[ $verbose == true ]] && echo\n[ \"$x\" = false ] && echo\n", ""},
		{"variable that holds other values", "cmd=false\ncmd=ls\n$cmd\n", ""},
		{"running the commands themselves", "if true; then a; fi\nfalse || b\n", ""},
		{"a string that is not a boolean", "[[ yes ]]\n", ""},
	})
}

func TestInvertedCondition(t *testing.T) {
	runCases(t, "inverted-condition", "", []ruleCase{
		{"negated not-equal", "if ! [[ $a != b ]]; then c; fi\n", "1:(top level)"},
		{"negation inside the test", "f() {\n  [[ ! $n -lt 3 ]] && a\n  [[ ! ( $x == y ) ]] && b\n}\n", "2:f 3:f"},
		{"arithmetic", "! (( a < b )) && c\n(( !(a == b) )) && d\n", "1:(top level) 2:(top level)"},
		{"message", "! [[ $n -le 3 ]]\n", "1:(top level)"},
		{"a negated file test has no opposite", "! [[ -f $f ]] && a\n[[ ! -d $d ]] && b\n", ""},
		{"string < has no >= in [[ ]]", "! [[ $a < $b ]]\n", ""},
		{"a negated logical expression", "! [[ $a == x && $b == y ]]\n", ""},
		{"a negated command", "! grep -q x f\n", ""},
	})
	fs, _ := findingsOf(t, "inverted-condition", "! [[ $n -le 3 ]]\n", "")
	if fs[0].Message != "negated comparison: use -gt instead of the !" {
		t.Errorf("message = %q", fs[0].Message)
	}
}

func TestConstantCondition(t *testing.T) {
	runCases(t, "constant-condition", "", []ruleCase{
		{"literal string", "if [[ \"yes\" ]]; then a; fi\n", "1:(top level)"},
		{"-n and -z of literals", "f() {\n  [[ -n x ]] && a\n  [[ -z '' ]] && b\n}\n", "2:f 3:f"},
		{"literal comparisons", "[[ 1 -eq 1 ]] && a\n[ a = b ] && c\ntest 2 -gt 1 && d\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"arithmetic of numbers", "if (( 0 )); then a; fi\n(( 2 > 1 )) && b\n", "1:(top level) 2:(top level)"},
		{"if true and if false", "if true; then a; fi\nif ! false; then b; fi\n", "1:(top level) 2:(top level)"},
		{"a loop that never runs", "while false; do a; done\nuntil true; do b; done\nwhile (( 0 )); do c; done\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"endless loops are unbounded-loop's", "while true; do a; done\nuntil false; do b; done\nwhile (( 1 )); do c; done\nwhile :; do d; done\n", ""},
		{"true and false words are boolean-literal's", "[[ false ]] && a\n[ true ] && b\n", ""},
		{"with an expansion", "[[ -n $x ]] && a\n[[ $a == b ]] && c\n(( n > 1 )) && d\n[ \"$x\" = y ] && e\n", ""},
		{"file tests read the disk", "[[ -f /etc/passwd ]] && a\n[ -d /tmp ] && b\n", ""},
	})
}

func TestInfiniteRecursion(t *testing.T) {
	runCases(t, "infinite-recursion", "", []ruleCase{
		{"unconditional self call", "f() {\n  echo x\n  f \"$@\"\n}\n", "3:f"},
		{"first statement", "loop() { loop; }\n", "1:loop"},
		{"guarded by a return", "countdown() {\n  [[ $1 -le 0 ]] && return\n  countdown $(( $1 - 1 ))\n}\n", ""},
		{"guarded by an if exit", "f() {\n  if [[ -z $1 ]]; then exit 0; fi\n  f\n}\n", ""},
		{"inside a condition", "f() {\n  if [[ $1 ]]; then f; fi\n  [[ $2 ]] && f\n}\n", ""},
		{"in a loop", "f() {\n  for d in */; do (cd \"$d\" && f); done\n}\n", ""},
		{"a return in a nested function does not guard", "f() {\n  g() { return; }\n  f\n}\n", "3:f"},
		{"background", "f() {\n  sleep 1\n  f &\n}\n", ""},
	})
}

func TestShadowedVariable(t *testing.T) {
	runCases(t, "shadowed-variable", "", []ruleCase{
		{"caller's local hides the global a callee sets", "count=0\nbump() { count=$((count + 1)); }\nrun() {\n  local count=5\n  bump\n}\n", "4:run"},
		{"through another call, read in arithmetic", "verbose=1\nlog() { (( verbose )) && echo \"$1\"; }\nstep() { log x; }\nmain() {\n  local verbose\n  step\n}\n", "5:main"},
		{"a local named like a global is what local is for", "i=0\nf() {\n  local i\n  for i in a b; do :; done\n}\n", ""},
		{"the callee declares its own local", "count=0\nbump() { local count=1; echo $count; }\nrun() {\n  local count=5\n  bump\n}\n", ""},
		{"no such global", "bump() { count=1; }\nrun() {\n  local count\n  bump\n}\n", ""},
		{"declare -g is the global", "count=0\nbump() { echo $count; }\nrun() {\n  declare -g count=5\n  bump\n}\n", ""},
		{"a function not called from there", "count=0\nbump() { echo $count; }\nrun() {\n  local count=5\n}\nbump\n", ""},
	})
}

func TestLoopVariableModified(t *testing.T) {
	runCases(t, "loop-variable-modified", "", []ruleCase{
		{"assigned in the body", "for f in *.txt; do\n  f=${f%.txt}\n  echo \"$f\"\ndone\n", "2:(top level)"},
		{"read, arithmetic, nested loop", "f() {\n  for x in 1 2; do\n    read -r x\n    (( x++ ))\n    for x in a; do :; done\n  done\n}\n", "3:f 4:f 5:f"},
		{"another variable", "for f in *; do\n  g=${f%.txt}\ndone\n", ""},
		{"in a subshell nothing changes", "for f in *; do\n  ( f=x )\n  y=$(f=z; echo)\ndone\n", ""},
		{"a c-style loop counter is the loop's", "for ((i = 0; i < 3; i++)); do :; done\n", ""},
		{"after the loop", "for f in a; do :; done\nf=x\n", ""},
		{"a local of the loop variable is the same variable", "g() {\n  for f in a.txt b.txt; do\n    local f=${f%.txt}\n    local f\n  done\n}\n", "3:g 4:g"},
		{"a local before the loop, declare -p in it", "g() {\n  local f\n  for f in a; do\n    declare -p f\n    local g=$f\n  done\n}\n", ""},
	})
}

func TestArithmeticErrexit(t *testing.T) {
	runCases(t, "arithmetic-errexit", "", []ruleCase{
		{"post-increment under set -e", "#!/bin/bash\nset -e\ni=0\n(( i++ ))\n", "4:(top level)"},
		{"in a function, loop, let", "#!/bin/bash\nset -euo pipefail\nf() {\n  for x in a; do\n    (( n = 0 ))\n    let count--\n  done\n}\n", "5:f 6:f"},
		{"errexit from the shebang", "#!/bin/bash -e\n(( total - 1 ))\n", "2:(top level)"},
		{"without set -e nothing stops", "#!/bin/bash\n(( i++ ))\n", ""},
		{"comparisons are asserts", "set -e\n(( a < b ))\n(( x && y ))\n(( !done ))\n", ""},
		{"pre-increment and non-zero literal", "set -e\n(( ++i ))\n(( 1 ))\n", ""},
		{"in a list or a condition", "set -e\n(( i++ )) || true\nif (( n - 1 )); then :; fi\n", ""},
		{"turned off again", "set -e\nset +e\n(( i++ ))\n", ""},
	})
}

func TestMissingDoubleDash(t *testing.T) {
	runCases(t, "missing-double-dash", "", []ruleCase{
		{"rm of a variable", "rm -f \"$file\"\n", "1:(top level)"},
		{"cp, mv, through sudo, an array", "f() {\n  cp $src dest/\n  sudo mv \"${files[@]}\" /srv/\n}\n", "2:f 3:f"},
		{"chmod's file, not its mode", "chmod 644 \"$f\"\nchown \"$owner\" /srv/x\n", "1:(top level)"},
		{"grep's pattern", "grep -q \"$pattern\" file\ngrep -e \"$pattern\" file\ngrep -e x \"$file\"\n", "1:(top level) 3:(top level)"},
		{"with --", "rm -rf -- \"$dir\"\ngrep -- \"$p\" f\n", ""},
		{"a literal first", "rm -f ./\"$f\" \"/srv/$f\" \"${dir}\"/x\n", "1:(top level)"},
		{"literal operands", "rm -f build.log\n", ""},
		{"another command", "echo \"$f\"\n", ""},
		{"a variable that only holds absolute paths", "dir=/var/cache\n[ -n \"$X\" ] && dir=\"/srv/$X\"\nrm -f \"$dir\"/icon.cache\n", ""},
		{"a variable from mktemp or pwd", "tmp=$(mktemp)\nhere=\"$(pwd)\"\ncat \"${tmp}\"\nrm -rf \"$here/x\"\n", ""},
		{"readlink -f, dirname of the script or of a path", "a=$(readlink -f \"$1\")\nb=$(dirname \"$0\")\nc=\"$(dirname \"${BASH_SOURCE[0]}\")\"\nd=$(dirname \"/srv/$1\")\nrm \"$a\" \"$b\" \"$c\" \"$d\"\n", ""},
		{"readlink prints the target as stored, dirname a relative path", "a=$(readlink \"$1\")\nrm \"$a\"\nb=$(dirname -- \"$1\")\nrm \"$b\"\n", "2:(top level) 4:(top level)"},
		{"a loop over absolute paths", "for f in /etc/*.conf; do cat \"$f\"; done\n", ""},
		{"a variable assigned something else too", "f=/etc/x\nf=$1\nrm \"$f\"\n", "3:(top level)"},
		{"a loop over relative names", "for f in *.txt; do rm \"$f\"; done\n", "1:(top level)"},
		{"a wrapper passes its options on purpose", "exec grep -E \"$@\"\nrm -f $*\n", ""},
	})
}

func TestGlobWithoutNullglob(t *testing.T) {
	runCases(t, "glob-without-nullglob", "", []ruleCase{
		{"loop over a glob", "for f in *.log; do\n  gzip \"$f\"\ndone\n", "1:(top level)"},
		{"in a function, a path glob", "f() {\n  for d in \"$root\"/*/; do echo \"$d\"; done\n}\n", "2:f"},
		{"nullglob set", "shopt -s nullglob\nfor f in *.log; do gzip \"$f\"; done\n", ""},
		{"failglob set with another option", "shopt -s extglob failglob\nfor f in *.log; do gzip \"$f\"; done\n", ""},
		{"nullglob unset is not set", "shopt -u nullglob\nfor f in *.log; do gzip \"$f\"; done\n", "2:(top level)"},
		{"existence check first", "for f in *.log; do\n  [[ -e $f ]] || continue\n  gzip \"$f\"\ndone\n", ""},
		{"if -f first", "for f in *.log; do\n  if [ -f \"$f\" ]; then gzip \"$f\"; fi\ndone\n", ""},
		{"check of another variable", "for f in *.log; do\n  [[ -e $g ]] || continue\ndone\n", "1:(top level)"},
		{"quoted pattern is a word", "for f in \"*.log\" a b; do :; done\n", ""},
		{"no glob", "for f in a b \"$@\"; do :; done\n", ""},
	})
}

func TestReadWithoutIFS(t *testing.T) {
	runCases(t, "read-without-ifs", "", []ruleCase{
		{"while read one line", "while read -r line; do echo \"$line\"; done < f\n", "1:(top level)"},
		{"in a pipe, in a function", "f() {\n  ls | while read -r name; do :; done\n}\n", "2:f"},
		{"IFS= prefix", "while IFS= read -r line; do :; done < f\n", ""},
		{"several variables split on purpose", "while read -r key value; do :; done < f\nwhile IFS=: read -r a b; do :; done < g\n", ""},
		{"read -a", "while read -ra parts; do :; done < f\n", ""},
		{"read outside a loop", "read -r answer\n", ""},
	})
}

func TestErrorToStdout(t *testing.T) {
	runCases(t, "error-to-stdout", "", []ruleCase{
		{"error text on stdout", "echo \"error: no config\"\n", "1:(top level)"},
		{"words of failure, printf, echo -e", "f() {\n  printf 'Cannot open %s\\n' \"$f\"\n  echo -e \"Failed to connect\"\n  echo \"deploy: error: bad host\"\n}\n", "2:f 3:f 4:f"},
		{"message before a failing exit", "[[ -f $c ]] || { echo \"no config at $c\"; exit 1; }\n", "1:(top level)"},
		{"message before return 2 in a branch", "f() {\n  if [[ -z $1 ]]; then\n    echo \"usage: f <name>\"\n    return 2\n  fi\n}\n", "3:f"},
		{"to stderr", "echo \"error: x\" >&2\necho \"error: y\" 1>&2\necho \"fatal\" >/dev/stderr\n", ""},
		{"a block or a function redirected to stderr", "{ echo \"error: x\"; exit 1; } >&2\ndie() {\n  echo \"fatal: $1\"\n  exit 1\n} >&2\n", ""},
		{"to a file or captured", "echo \"error: x\" >>log\nmsg=$(echo \"error: x\")\necho \"error\" | logger\n", ""},
		{"exit 0 is no failure", "echo \"done\"\nexit 0\n", ""},
		{"usage on --help goes to stdout", "echo \"usage: deploy.sh <host>\"\n", ""},
		{"error in the middle of a word is not an error", "echo \"terror\"\necho \"errors found: 0\"\n", ""},
	})
}

func TestIFSNotRestored(t *testing.T) {
	runCases(t, "ifs-not-restored", "", []ruleCase{
		{"IFS changed for the script", "IFS=,\nread -r a b <<< \"$x\"\n", "1:(top level)"},
		{"in a function without local", "f() {\n  IFS=:\n  echo $PATH\n}\n", "2:f"},
		{"local IFS", "f() {\n  local IFS=:\n  echo $PATH\n}\n", ""},
		{"restored from a saved value", "old=$IFS\nIFS=,\nread -r a b\nIFS=$old\n", ""},
		{"unset IFS", "f() {\n  IFS=,\n  read -r a b\n  unset IFS\n}\n", ""},
		{"default value back", "IFS=,\nset -- $x\nIFS=$' \\t\\n'\n", ""},
		{"prefix of a command", "IFS=, read -r a b\n", ""},
		{"strict mode at the top", "set -euo pipefail\nIFS=$'\\n\\t'\n", ""},
		{"strict mode value in a function", "f() {\n  IFS=$'\\n\\t'\n}\n", "2:f"},
		{"in a subshell", "( IFS=,; echo $x )\n", ""},
		{"restored before is no restore", "IFS=$old\nIFS=,\n", "2:(top level)"},
	})
}

func TestCurlWithoutFail(t *testing.T) {
	runCases(t, "curl-without-fail", "", []ruleCase{
		{"piped", "curl -s https://api/x | jq .name\n", "1:(top level)"},
		{"captured, in a function", "f() {\n  body=$(curl -sS \"$url\")\n}\n", "2:f"},
		{"to a file", "curl -sSLo app.tgz \"$url\"\ncurl \"$url\" > page.html\ncurl --output x \"$url\"\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"a glued value is not an option", "curl -s -ofile https://x\n", "1:(top level)"},
		{"with --fail", "curl -fsSL https://x | bash -n\ncurl --fail -o x https://y\nv=$(curl -sf https://z)\ncurl -sS --fail-with-body \"$u\" > f\n", ""},
		{"--fail-early alone exits 0 on a 404", "curl -sS --fail-early -o x \"$u\"\ncurl -f --fail-early -o y \"$u\"\n", "1:(top level)"},
		{"status checked by hand", "code=$(curl -s -o /dev/null -w '%{http_code}' \"$u\")\n", ""},
		{"to the terminal", "curl https://example.com\n", ""},
		{"through sudo", "sudo curl -s -o /usr/local/bin/x \"$u\"\n", "1:(top level)"},
		{"a bashx mock is not curl", "test_x() {\n  mock curl --stdout ok\n  out=\"$(curl -s https://a)\"\n}\n", ""},
		{"nor a function of the file", "curl() { echo stub; }\nv=$(curl -s https://a)\n", ""},
	})
}
