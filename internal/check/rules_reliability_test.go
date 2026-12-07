package check

import "testing"

func TestNetworkTimeout(t *testing.T) {
	runCases(t, "network-timeout", "", []ruleCase{
		{"curl without timeout", "curl -fsS https://x\n", "1:(top level)"},
		{"curl --max-time", "curl --max-time 5 https://x\ncurl --max-time=5 https://x\n", ""},
		{"curl -m", "curl -fsS -m 5 https://x\ncurl -m5 https://x\n", ""},
		{"curl --connect-timeout alone: a silent server hangs it", "curl --connect-timeout 3 https://x\ncurl --connect-timeout 3 -m 30 https://x\n", "1:(top level)"},
		{"wget without timeout", "wget -qO- https://x\n", "1:(top level)"},
		{"wget timeouts", "wget --timeout=5 https://x\nwget -T 5 https://x\nwget --read-timeout 5 https://x\n", ""},
		{"wget timeouts on the connection alone", "wget --connect-timeout=5 https://x\nwget --dns-timeout=5 https://x\n", "1:(top level) 2:(top level)"},
		{"ssh without timeout", "f() {\n  ssh host true\n}\n", "2:f"},
		{"options in an array constant", "readonly SSH_OPTS=(-o ConnectTimeout=10)\nf() {\n  ssh \"${SSH_OPTS[@]}\" host true\n}\n", ""},
		{"curl options in a variable", "CURL_OPTS='--max-time 5'\ncurl $CURL_OPTS https://x\n", ""},
		{"an array without a timeout", "opts=(-p 22)\nssh \"${opts[@]}\" host true\n", "2:(top level)"},
		{"ssh -o ConnectTimeout", "ssh -o ConnectTimeout=5 host true\nssh -oConnectTimeout=5 host\nssh -o 'BatchMode=yes' -o ConnectTimeout=5 host\n", ""},
		{"scp and sftp", "scp a host:b\nsftp host\n", "1:(top level) 2:(top level)"},
		{"scp with timeout", "scp -o ConnectTimeout=5 a host:b\n", ""},
		{"nc without -w", "nc -z host 22\n", "1:(top level)"},
		{"nc -w and ncat -w", "nc -w 3 -z host 22\nncat -w3 host 22\n", ""},
		{"nc listening waits on purpose", "nc -l 8080\n", ""},
		{"timeout wrapper", "timeout 10 curl https://x\ntimeout -k 5 30 ssh host true\n", ""},
		{"through sudo", "sudo curl https://x\n", "1:(top level)"},
		{"a bashx mock is not the real command", "test_x() {\n  bin=\"$(test::mock_command curl 'echo hi')\"\n  PATH=\"$bin:$PATH\" curl -s url\n  mock ssh --exit 3\n  ssh host true\n}\n", ""},
		{"rsync to a host", "rsync -a src/ host:dst/\nrsync -a rsync://host/m dst\n", "1:(top level) 2:(top level)"},
		{"local rsync", "rsync -a src/ dst/\n", ""},
		{"rsync timeouts", "rsync --timeout=30 -a src/ host:dst/\nrsync -e 'ssh -o ConnectTimeout=5' a host:b\n", ""},
		{"rsync --contimeout alone", "rsync --contimeout=5 a host::m\n", "1:(top level)"},
		{"a string mentioning curl", "echo 'curl https://x'\n", ""},
	})
	fs, _ := findingsOf(t, "network-timeout", "f() {\n  curl -fsS https://x\n}\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != "curl has no timeout: it hangs the script when the other end does not answer; add --max-time" {
		t.Errorf("finding = %+v", f)
	}
}

func TestBackgroundNotWaited(t *testing.T) {
	runCases(t, "background-not-waited", "", []ruleCase{
		{"never waited", "sync_files &\necho done\n", "1:(top level)"},
		{"wait after", "sync_files &\nbuild\nwait\n", ""},
		{"wait for its pid", "f() {\n  sync_files &\n  local pid=$!\n  wait \"$pid\"\n}\n", ""},
		{"wait before does not count", "wait\nsync_files &\n", "2:(top level)"},
		{"in a loop, waited after", "for h in a b; do\n  ping_host \"$h\" &\ndone\nwait\n", ""},
		{"disowned on purpose", "server &\ndisown\n", ""},
		{"killed later", "spinner &\npid=$!\nwork\nkill \"$pid\"\n", ""},
		{"detached with nohup or setsid", "nohup server >/dev/null 2>&1 &\nsetsid worker &\n", ""},
		{"wait -n", "a &\nb &\nwait -n\n", ""},
		{"each one reported", "a &\nb &\n", "1:(top level) 2:(top level)"},
	})
	fs, _ := findingsOf(t, "background-not-waited", "f() {\n  sync_files &\n}\n", "")
	if f := fs[0]; f.Line != 2 || f.Function != "f" || f.Message != "command runs in the background and nothing waits for it: its failure goes unnoticed; wait for it, or disown it on purpose" {
		t.Errorf("finding = %+v", f)
	}
}

func TestWaitWithoutStatus(t *testing.T) {
	runCases(t, "wait-without-status", "", []ruleCase{
		{"status ignored", "build &\npid=$!\nwait \"$pid\"\necho done\n", "3:(top level)"},
		{"in an if", "build &\nif ! wait \"$!\"; then exit 1; fi\n", ""},
		{"in a list", "build &\npid=$!\nwait \"$pid\" || exit 1\n", ""},
		{"in a while", "a &\nb &\nwhile wait -n; do :; done\n", ""},
		{"$? read next", "build &\npid=$!\nwait \"$pid\"\nrc=$?\n", ""},
		{"$? on the same line", "build &\npid=$!\nwait \"$pid\"; rc=$?\n", ""},
		{"errexit stops on failure", "#!/bin/bash\nset -euo pipefail\nbuild &\npid=$!\nwait \"$pid\"\n", ""},
		{"wait -n ignored", "a &\nb &\nwait -n\n", "3:(top level)"},
		{"in a function", "f() {\n  build &\n  wait \"$!\"\n}\n", "3:f"},
		{"wait alone always returns 0, even under errexit", "#!/bin/bash\nset -e\na &\nb &\nwait\n", "5:(top level)"},
		{"wait alone in an if still returns 0", "a &\nif wait; then echo ok; fi\n", "2:(top level)"},
		{"wait alone with no job is no-op", "wait\n", ""},
	})
	fs, _ := findingsOf(t, "wait-without-status", "a &\nwait \"$!\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "the status of wait is not checked: a failed background command goes unnoticed; use wait \"$pid\" || …, or set -e" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = findingsOf(t, "wait-without-status", "a &\nwait\n", "")
	if f := fs[0]; f.Message != "wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it" {
		t.Errorf("finding = %+v", f)
	}
}

func TestLibrarySideEffects(t *testing.T) {
	runCases(t, "library-side-effects", "", []ruleCase{
		{"set in a library", "set -euo pipefail\nlib::f() { :; }\n", "1:(top level)"},
		{"definitions only", "# Helpers.\nreadonly LIB_DIR=/opt/lib\nLOG_LEVEL=info\ndeclare -A COLORS=([red]=31)\nexport PATH\nlib::f() { :; }\n", ""},
		{"sources other libraries", "source \"${LIB_DIR}/log.sh\"\n. ./net.sh\nlib::f() { :; }\n", ""},
		{"include guard", "[[ -n ${LIB_LOADED:-} ]] && return 0\nLIB_LOADED=1\nif [[ -n ${X:-} ]]; then return; fi\nlib::f() { :; }\n", ""},
		{"defaults with :", ": \"${LOG_LEVEL:=info}\"\nlib::f() { :; }\n", ""},
		{"shopt, cd, trap, exit and commands", "shopt -s extglob\ncd /srv\ntrap 'rm -f x' EXIT\nmkdir -p /var/cache/x\nexit 0\nlib::f() { :; }\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level) 5:(top level)"},
		{"a command inside an if", "if [[ -d /srv ]]; then cd /srv; fi\nlib::f() { :; }\n", "1:(top level)"},
		{"a script is not a library", "#!/bin/bash\nset -euo pipefail\nmain() { :; }\nmain \"$@\"\n", ""},
		{"no shebang and no function: a script run with bash x.sh", "set -e\necho hi\n", ""},
		{"no shebang, main \"$@\": a script run with bash x.sh", "set -e\nmain() { :; }\nmain \"$@\"\n", ""},
	})
	fs, _ := findingsOf(t, "library-side-effects", "set -e\nlib::f() { :; }\n", "")
	if f := fs[0]; f.Message != "set runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = findingsOf(t, "library-side-effects", "mkdir -p /x\nlib::f() { :; }\n", "")
	if f := fs[0]; f.Message != "mkdir runs when a script sources this library: a library should only define functions and constants; move it into a function" {
		t.Errorf("message = %q", f.Message)
	}
	fs, _ = findingsOf(t, "library-side-effects", "command -v jq >/dev/null || exit 0\nlib::f() { :; }\n", "")
	if f := fs[0]; f.Message != "exit runs when a script sources this library: it ends the run of every script that does; a library should only define functions and constants" {
		t.Errorf("message = %q", f.Message)
	}
}

func TestExitInLibrary(t *testing.T) {
	runCases(t, "exit-in-library", "", []ruleCase{
		{"exit in a library function", "lib::need() {\n  command -v \"$1\" >/dev/null || exit 1\n}\n", "2:lib::need"},
		{"return is fine", "lib::need() {\n  command -v \"$1\" >/dev/null || return 1\n}\n", ""},
		{"exit in a subshell", "lib::f() {\n  ( cd /x || exit 1; make )\n  v=$(cd /y || exit 1; pwd)\n}\n", ""},
		{"exit in a script is fine", "#!/bin/bash\ndie() {\n  echo \"$1\" >&2\n  exit 1\n}\n", ""},
		{"nested function", "lib::f() {\n  g() { exit 2; }\n}\n", "2:g"},
		{"top level exit is library-side-effects", "exit 0\n", ""},
		{"a script run with bash x.sh", "die() { exit 1; }\nmain() { die; }\nmain \"$@\"\n", ""},
	})
}

func TestPushdWithoutPopd(t *testing.T) {
	runCases(t, "pushd-without-popd", "", []ruleCase{
		{"pushd without popd", "f() {\n  pushd /srv >/dev/null\n  make\n}\n", "2:f"},
		{"balanced", "f() {\n  pushd /srv >/dev/null || return\n  make\n  popd >/dev/null\n}\n", ""},
		{"two pushds, one popd: the last is left", "f() {\n  pushd a\n  pushd b\n  popd\n}\n", "3:f"},
		{"top level", "pushd /srv\nmake\n", "1:(top level)"},
		{"top level balanced, function apart", "pushd /srv\nf() { popd; }\npopd\n", ""},
		{"in a subshell", "f() {\n  ( pushd /srv && make )\n}\n", ""},
		{"popd in a nested function does not count", "f() {\n  pushd /srv\n  g() { popd; }\n}\n", "2:f"},
	})
}

func TestMissingArgCheck(t *testing.T) {
	runCases(t, "missing-arg-check", "", []ruleCase{
		{"reads $1 unchecked", "greet() {\n  echo \"hello $1\"\n}\n", "2:greet"},
		{"${1:?}", "greet() {\n  local name=\"${1:?usage: greet <name>}\"\n  echo \"$1\"\n}\n", ""},
		{"default value", "greet() {\n  local name=\"${1:-world}\"\n}\n", ""},
		{"$# test", "greet() {\n  (( $# == 1 )) || return 2\n  echo \"$1\"\n}\n", ""},
		{"[[ -z $1 ]]", "greet() {\n  [[ -z $1 ]] && return 2\n  echo \"$1\"\n}\n", ""},
		{"[ -n \"$1\" ]", "greet() {\n  if [ -n \"$1\" ]; then echo \"$1\"; fi\n}\n", ""},
		{"[ \"x$1\" = \"x\" ]", "f() {\n  if [ \"x$1\" = \"x\" ]; then return 1; fi\n  echo \"$1\"\n}\n", ""},
		{"[ \"$1\" = \"\" ] and [[ $2 == '' ]]", "f() {\n  [ \"$1\" = \"\" ] && return 1\n  [[ $2 == '' ]] && return 1\n  echo \"$1$2\"\n}\n", ""},
		{"shift-based parsing", "parse() {\n  while [[ ${1:-} ]]; do echo \"$1\"; shift; done\n}\n", ""},
		{"$1 checked, $2 not", "f() {\n  local a=\"${1:?}\"\n  echo \"$2\"\n}\n", "3:f"},
		{"one finding per function", "f() {\n  echo \"$1\" \"$2\"\n}\n", "2:f"},
		{"no parameters read", "f() {\n  echo \"$@\"\n}\n", ""},
		{"nounset stops the script already", "#!/bin/bash\nset -u\nf() {\n  echo \"$1\"\n}\n", ""},
		{"nounset in the shebang", "#!/bin/bash -eu\nf() {\n  echo \"$1\"\n}\n", ""},
		{"an empty [ ] does not crash", "f() {\n  [ ]\n  echo \"$1\"\n}\n", "3:f"},
	})
	fs, _ := findingsOf(t, "missing-arg-check", "greet() {\n  echo \"hello $1\"\n}\n", "")
	if f := fs[0]; f.Col != 15 || f.Message != "greet reads $1 without checking that it was given: an empty value goes on silently; use ${1:?…}, a default ${1:-…}, or test $#" {
		t.Errorf("finding = %+v", f)
	}
}

func TestBashVersion(t *testing.T) {
	runCases(t, "bash-version", "", []ruleCase{
		{"associative array", "declare -A colors=([red]=31)\n", "1:(top level)"},
		{"local -A in a function", "f() {\n  local -A seen\n}\n", "2:f"},
		{"indexed array is 2.0", "declare -a list\nlocal_list=(a b)\n", ""},
		{"case conversion", "echo \"${name,,}\" \"${name^^}\" \"${name^}\" \"${name,}\"\n", "1:(top level) 1:(top level) 1:(top level) 1:(top level)"},
		{"mapfile and readarray", "mapfile -t lines < f\nreadarray -t more < g\n", "1:(top level) 2:(top level)"},
		{"|& and &>>", "make |& tee log\nmake &>> log\n", "1:(top level) 2:(top level)"},
		{";& and ;;&", "case $x in\n  a) echo a ;&\n  b) echo b ;;&\n  *) : ;;\nesac\n", "2:(top level) 3:(top level)"},
		{"coproc", "coproc cat\n", "1:(top level)"},
		{"brace expansion with a step", "for i in {0..10..2}; do :; done\necho {1..3}\n", "1:(top level)"},
		{"globstar", "shopt -s globstar\n", "1:(top level)"},
		{"[[ -v ]]", "[[ -v name ]] && echo set\n", "1:(top level)"},
		{"negative slice length", "echo \"${s:1:-1}\"\necho \"${s:1:2}\"\n", "1:(top level)"},
		{"declare -g", "f() {\n  declare -g x=1\n}\n", "2:f"},
		{"negative index", "echo \"${a[-1]}\"\necho \"${a[1]}\"\n", "1:(top level)"},
		{"namerefs", "f() {\n  local -n ref=$1\n}\n", "2:f"},
		{"export -n is no nameref", "export -n PATH\n", ""},
		{"wait -n", "a &\nwait -n\n", "2:(top level)"},
		{"@ transformations", "echo \"${v@Q}\"\n", "1:(top level)"},
		{"bash 5 variables", "echo \"$EPOCHSECONDS\" \"${EPOCHREALTIME}\"\necho $SRANDOM\n", "1:(top level) 1:(top level) 2:(top level)"},
		{"in strings, not code", "echo 'declare -A and ${v,,}'\n", ""},
	})
	if _, got := findingsOf(t, "bash-version", "echo \"${v@Q}\" $EPOCHSECONDS $SRANDOM\nwait -n\n", "rules:\n  bash-version: {options: {target: \"5.0\"}}\n"); got != "1:(top level)" {
		t.Errorf("target 5.0: only SRANDOM (5.1) left, got %q", got)
	}
	if _, err := Resolve(cfgWith(t, "rules:\n  bash-version: {options: {target: \"latest\"}}\n")); err == nil {
		t.Errorf("an unreadable target: want a configuration error")
	}
	fs, _ := findingsOf(t, "bash-version", "declare -A m\n", "")
	if f := fs[0]; f.Message != "declare -A (associative array) needs bash 4.0, newer than the 3.2 targeted: macOS still ships bash 3.2; raise rules.bash-version.options.target if you do not support it" {
		t.Errorf("message = %q", f.Message)
	}
	if _, got := findingsOf(t, "bash-version", "declare -A m\n", "rules:\n  bash-version: {options: {target: \"4.0\"}}\n"); got != "" {
		t.Errorf("target 4.0: %q", got)
	}
}

func TestMissingUsage(t *testing.T) {
	runCases(t, "missing-usage", "", []ruleCase{
		{"reads $1 at the top level", "#!/bin/bash\nhost=$1\nssh \"$host\" uptime\n", "1:"},
		{"a usage function", "#!/bin/bash\nusage() { echo \"usage: x <host>\" >&2; }\n[[ $# -eq 1 ]] || { usage; exit 2; }\n", ""},
		{"a usage string", "#!/bin/bash\n(( $# )) || { echo 'Usage: x <host>' >&2; exit 2; }\n", ""},
		{"--help handled", "#!/bin/bash\ncase $1 in --help) man x ;; esac\n", ""},
		{"getopts handles -h", "#!/bin/bash\nwhile getopts 'vh' o; do\n  case $o in\n    h) show_doc ;;\n  esac\ndone\n", ""},
		{"-h pattern", "#!/bin/bash\ncase \"$1\" in -h) show_doc ;; esac\n", ""},
		{"getopts", "#!/bin/bash\nwhile getopts 'v' o; do :; done\n", "1:"},
		{"main reads its arguments", "#!/bin/bash\nmain() {\n  local host=$1\n}\nmain \"$@\"\n", "1:"},
		{"passes $@ through only", "#!/bin/bash\nexec /opt/app/bin/app \"$@\"\n", ""},
		{"a wrapper that looks at $# then execs", "#!/bin/sh\nif test $# = 0; then trigger; exit 0; fi\nexec /sbin/real \"$@\"\n", ""},
		{"function arguments do not count", "#!/bin/bash\nf() { echo \"$1\"; }\nf x\n", ""},
		{"a library is no script", "f() { :; }\nx=$1\n", ""},
	})
	fs, _ := findingsOf(t, "missing-usage", "#!/bin/bash\nx=$1\n", "")
	if f := fs[0]; f.Function != "" || f.Message != "script takes arguments and says nowhere how to call it: print a usage on -h, --help and bad arguments" {
		t.Errorf("finding = %+v", f)
	}
}

func TestRetryWithoutBackoff(t *testing.T) {
	runCases(t, "retry-without-backoff", "", []ruleCase{
		{"until a command, constant sleep", "until curl -fsS https://x; do\n  sleep 2\ndone\n", "2:(top level)"},
		{"for with break", "f() {\n  for i in 1 2 3; do\n    scp a h:b && break\n    sleep 5s\n  done\n}\n", "4:f"},
		{"backoff from the counter", "for i in 1 2 3; do\n  scp a h:b && break\n  sleep $((i * 2))\ndone\n", ""},
		{"backoff from a variable", "until ping -c1 h; do\n  sleep \"$delay\"\n  delay=$((delay * 2))\ndone\n", ""},
		{"pacing loop, not a retry", "i=0\nwhile [[ $i -lt 5 ]]; do\n  work\n  sleep 1\n  i=$((i + 1))\ndone\n", ""},
		{"until a test, no break", "until [[ -f /tmp/ready ]]; do sleep 1; done\n", ""},
		{"while true with break", "while true; do\n  check && break\n  sleep 0.5\ndone\n", "3:(top level)"},
		{"sleep in an inner loop belongs to it", "for h in a b; do\n  for i in 1 2; do :; done\n  sleep 3\ndone\n", ""},
	})
	fs, _ := findingsOf(t, "retry-without-backoff", "until curl -fsS https://x; do sleep 2; done\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "retry waits a constant 2 between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt))" {
		t.Errorf("finding = %+v", f)
	}
}

func TestTmpWithoutCleanup(t *testing.T) {
	runCases(t, "tmp-without-cleanup", "", []ruleCase{
		{"mktemp without trap", "tmp=$(mktemp)\necho x >\"$tmp\"\n", "1:(top level)"},
		{"trap EXIT removing it", "tmp=$(mktemp -d)\ntrap 'rm -rf \"$tmp\"' EXIT\n", ""},
		{"trap set before", "trap 'rm -f \"${tmp:-}\"' EXIT\ntmp=$(mktemp)\n", ""},
		{"trap 0", "tmp=$(mktemp)\ntrap 'rm -f \"$tmp\"' 0\n", ""},
		{"trap action in a variable bashq cannot read", "tmp=$(mktemp)\ntrap \"${CLEANUP}\" 0 INT\n", ""},
		{"trap calling a cleanup function", "cleanup() { rm -rf \"$work\"; }\ntrap cleanup EXIT\nwork=\"$(mktemp -d)\"\n", ""},
		{"trap on INT only misses the normal exit", "tmp=$(mktemp)\ntrap 'rm -f \"$tmp\"' INT TERM\n", "1:(top level)"},
		{"trap EXIT about something else", "tmp=$(mktemp)\ntrap 'echo bye' EXIT\n", "1:(top level)"},
		{"in a function, local", "f() {\n  local dir\n  dir=$(mktemp -d)\n}\n", "3:f"},
		{"trap RETURN misses exit, set -e and Ctrl-C", "f() {\n  local dir\n  dir=$(mktemp -d)\n  trap 'rm -rf \"$dir\"' RETURN\n}\n", "3:f"},
		{"trap RETURN and trap EXIT", "trap 'rm -rf \"${dir:-}\"' EXIT\nf() {\n  dir=$(mktemp -d)\n  trap 'rm -rf \"$dir\"' RETURN\n}\n", ""},
		{"one finding per variable", "tmp=$(mktemp)\ntmp=$(mktemp)\n", "1:(top level)"},
		{"mktemp printed, not kept", "echo \"$(mktemp -u)\"\n", ""},
	})
	fs, _ := findingsOf(t, "tmp-without-cleanup", "tmp=$(mktemp)\n", "")
	if f := fs[0]; f.Message != "tmp holds a file from mktemp that no trap removes: an error or Ctrl-C leaves it behind; add trap 'rm -rf \"$tmp\"' EXIT" {
		t.Errorf("message = %q", f.Message)
	}
}
