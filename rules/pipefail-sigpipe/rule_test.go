package pipefailsigpipe

import (
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestPipefailSigpipe(t *testing.T) {
	const strict = "#!/bin/bash\nset -euo pipefail\n"
	checktest.Cases(t, "pipefail-sigpipe", "", []checktest.Case{
		// Readers that stop early.
		{"grep -q is the status of a function", strict + "has_fix() {\n  git log | grep -q fix\n}\n", "4:has_fix"},
		{"grep -q in an if", strict + "if git log | grep -q fix; then echo yes; fi\n", "3:(top level)"},
		{"grep -q in combined options", strict + "if docker ps | grep -qE '^web'; then :; fi\n", "3:(top level)"},
		{"grep --quiet and --silent", strict + "if ps aux | grep --quiet x; then :; fi\nif ps aux | grep --silent x; then :; fi\n", "3:(top level) 4:(top level)"},
		{"grep -q after the pattern", strict + "if git log | grep fix -q; then :; fi\n", "3:(top level)"},
		{"grep -m", strict + "x=$(git log | grep -m 1 fix)\ny=$(git log | grep --max-count=1 fix)\nz=$(git log | grep -im1 fix)\n", "3:(top level) 4:(top level) 5:(top level)"},
		{"head -n 1 in an assignment under set -e", strict + "first=$(find . -type f | head -n 1)\n", "3:(top level)"},
		{"head in every spelling", strict + "a=$(ls | head)\nb=$(ls | head -1)\nc=$(ls | head --lines=3)\nd=$(ls | head -c 32)\n", "3:(top level) 4:(top level) 5:(top level) 6:(top level)"},
		{"sed that quits", strict + "a=$(journalctl | sed -n '1p;q')\nb=$(journalctl | sed 5q)\nc=$(curl -sI x | sed '/^$/q')\nd=$(journalctl | sed -n '/x/{p;q}')\ne=$(journalctl | sed -e 's/a/b/' -e 2q)\n",
			"3:(top level) 4:(top level) 5:(top level) 6:(top level) 7:(top level)"},
		{"awk that exits", strict + "a=$(getent passwd | awk -F: '$1 == \"root\" { print $3; exit }')\nb=$(git log | awk \"/$re/ { print; exit }\")\n", "3:(top level) 4:(top level)"},
		{"read as a stage", strict + "shopt -s lastpipe\ngit log | read -r first\n", "4:(top level)"},
		{"a stage in the middle", strict + "git log | head -n 5 | sort\n", "3:(top level)"},
		{"a function writes", strict + "list() { find .; }\nfirst=$(list | head -n 1)\n", "4:(top level)"},
		{"a loop writes", strict + "first=$(for f in *; do echo \"$f\"; done | head -n 1)\n", "3:(top level)"},
		{"a filter of a file writes", strict + "pw=$(tr -dc 'a-z' </dev/urandom | head -c 16)\n", "3:(top level)"},
		{"a command through sudo", strict + "if sudo journalctl | LC_ALL=C grep -q x; then :; fi\n", "3:(top level)"},
		{"|& pipes stderr too", strict + "if make |& grep -q error; then :; fi\n", "3:(top level)"},
		// Where the status counts.
		{"pipefail in the shebang", "#!/bin/bash -eo pipefail\nfirst=$(ls | head -n 1)\n", "2:(top level)"},
		{"pipefail without errexit, in a condition", "#!/bin/bash\nset -o pipefail\nwhile git log | grep -q wip; do sleep 1; done\n", "3:(top level)"},
		{"a negated condition", strict + "if ! git log | grep -q fix; then echo none; fi\n", "3:(top level)"},
		{"until a reader matches", strict + "until kubectl get pods | grep -q Running; do sleep 5; done\n", "3:(top level)"},
		{"&& skips the rest", "#!/bin/bash\nset -o pipefail\ngit log | grep -q fix && echo fixed\necho done\n", "3:(top level)"},
		{"|| runs a fallback", "#!/bin/bash\nset -o pipefail\nfirst=$(ls | head -n 1) || first=none\necho \"$first\"\n", "3:(top level)"},
		{"an array assignment", strict + "files=($(ls | head -n 5))\n", "3:(top level)"},
		{"a subshell under set -e", strict + "(\n  git log | head -n 1\n  echo done\n)\n", "4:(top level)"},
		{"the last command of the script", "#!/bin/bash\nset -o pipefail\ngit log | grep -q fix\n", "3:(top level)"},
		{"the last command of a branch that ends a function", "#!/bin/bash\nset -o pipefail\nf() {\n  if [[ $1 ]]; then\n    git log | grep -q \"$1\"\n  fi\n}\n", "5:f"},
		// Not reported: pipefail off.
		{"without pipefail", "#!/bin/bash\nset -eu\nif git log | grep -q fix; then :; fi\n", ""},
		{"a library without options", "f() {\n  git log | grep -q fix\n}\n", ""},
		{"pipefail turned off before, in the function", strict + "f() {\n  set +o pipefail\n  git log | grep -q fix\n}\n", ""},
		{"pipefail turned off around the pipeline", strict + "set +o pipefail\nfirst=$(ls | head -n 1)\nset -o pipefail\n", ""},
		{"pipefail turned on after the pipeline", "#!/bin/bash\nset -e\nfirst=$(ls | head -n 1)\nset -o pipefail\n", ""},
		// Not reported: the status is ignored.
		{"|| true", strict + "first=$(ls | head -n 1) || true\ngit log | grep -q fix || :\n", ""},
		{"|| a test of status 141", strict + "ls | head -n 1 || [[ $? -eq 141 ]]\n", ""},
		{"local hides the status", strict + "f() {\n  local first=$(ls | head -n 1)\n  echo \"$first\"\n}\n", ""},
		{"export and readonly hide it too", strict + "export A=$(ls | head -n 1)\nreadonly B=$(ls | head -n 1)\n", ""},
		{"a substitution in an argument", strict + "echo \"first: $(ls | head -n 1)\"\n[[ -n $(git log | grep -m 1 fix) ]]\n", ""},
		{"a process substitution", strict + "while read -r f; do echo \"$f\"; done < <(ls | head -n 5)\n", ""},
		{"not the last command of $( )", strict + "x=$(ls | head -n 1; echo end)\n", ""},
		{"a later substitution gives the status", strict + "x=$(ls | head -n 1)$(date)\n", ""},
		{"a statement without set -e", "#!/bin/bash\nset -o pipefail\ngit log | head -n 1\necho done\n", ""},
		{"in the background", strict + "git log | head -n 1 >first.txt &\nwait\n", ""},
		{"set -e is off in $( ) for the commands before the last", strict + "x=$(git log | head -n 1 >/dev/null; date)\n", ""},
		// Not reported: the reader reads to the end.
		{"readers that read everything", strict + "a=$(git log | grep fix)\nb=$(git log | grep -c fix)\nc=$(git log | wc -l)\nd=$(git log | sort)\ne=$(git log | tail -n 1)\nf=$(git log | awk 'NR == 1')\ng=$(git log | sed -n 1p)\nh=$(git log | head -n -5)\ni=$(git log | sed '$q')\nj=$(git log | cmp -s - x)\n", ""},
		{"q and exit in strings, regexes, END", strict + "a=$(git log | sed 's/q/x/')\nb=$(git log | sed -n '/quit/p')\nc=$(git log | sed 'y/abc/qrs/')\nd=$(git log | sed ':a;N;$!ba;s/\\n/ /g')\ne=$(git log | awk '{ print \"exit\" }')\nf=$(git log | awk '/exit/ { n++ } END { print n; exit }')\ng=$(git log | sed '${p;q}')\n", ""},
		{"awk exit in a function", strict + "x=$(git log | awk 'function f() { exit } { f() }')\n", ""},
		{"a reader that fails when it stops", strict + "if getent passwd | awk -F: '$1 == \"x\" { exit 1 }'; then :; fi\nif git log | sed '/x/q1'; then :; fi\nif git log | awk '/x/ { exit code }'; then :; fi\n", ""},
		{"a reader that succeeds when it stops", strict + "if git log | awk '/x/ { exit(0) }'; then :; fi\nif git log | sed '/x/q0'; then :; fi\n", "3:(top level) 4:(top level)"},
		{"read -d reads to a delimiter", strict + "git log | read -r -d '' all\n", ""},
		{"a reader of a file", strict + "x=$(git log | grep -m 1 fix CHANGELOG)\ny=$(git log | head -n 1 <file)\nz=$(git log | grep -rq fix)\n", ""},
		{"the reader comes first", strict + "first=$(head -n 1 big.log | tr a b)\n", ""},
		// Not reported: the writer cannot fill the pipe.
		{"echo and printf write once", strict + "if echo \"$out\" | grep -q error; then :; fi\nfirst=$(printf '%s\\n' \"${files[@]}\" | head -n 1)\n", ""},
		{"a filter of echo", strict + "if echo \"$PATH\" | tr ':' '\\n' | grep -qx /usr/bin; then :; fi\n", ""},
		{"a here-string", strict + "first=$(tr a b <<<\"$x\" | head -n 1)\nif grep -q x <<<\"$out\"; then :; fi\n", ""},
		{"commands that print a line", strict + "if uname -s | grep -q Linux; then :; fi\nif id -nG | grep -qw docker; then :; fi\nv=$(java -version 2>&1 | head -n 1)\nif cat /proc/version | grep -qi microsoft; then :; fi\nif command -v gsed | grep -q /; then :; fi\nif file \"$f\" | grep -q text; then :; fi\nif git remote -v | grep -q origin; then :; fi\n", ""},
		{"the version of a command in a variable", strict + "v=$(\"$GPG\" --version | head -n 1)\nw=$($PYTHON -V 2>&1 | sed 1q)\n", ""},
		{"a bounded reader before", strict + "if git log | tail -n 20 | grep -q fix; then :; fi\n", ""},
		{"one finding for the first reader", strict + "if git log | head -n 5 | grep -q fix; then :; fi\n", "3:(top level)"},
		{"the writer's output goes elsewhere", strict + "if make >build.log | grep -q x; then :; fi\n", ""},
		{"a writer that ignores its failure", strict + "x=$({ yes || true; } | head -n 5)\n", ""},
	})
	fs, _ := checktest.Findings(t, "pipefail-sigpipe", strict+"has_fix() {\n  git log | grep -q fix\n}\n", "")
	if f := fs[0]; f.Col != 13 || f.Severity != "warning" ||
		f.Message != "grep -q stops reading at the first match: git gets SIGPIPE when its output is long, and pipefail fails the pipeline; use grep … >/dev/null, or match on a variable" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "pipefail-sigpipe", strict+"first=$(find . | head -n 5)\n", "")
	if f := fs[0]; f.Message != "head stops reading after its first lines: find gets SIGPIPE when its output is long, and pipefail fails the pipeline; use sed -n 1,5p, which reads to the end" {
		t.Errorf("finding = %+v", f)
	}
	// Reading to the end of a writer that never ends would hang.
	for _, script := range []string{"pw=$(tr -dc 'a-z' </dev/urandom | head -c 16)\n", "if tail -f app.log | grep -q ready; then :; fi\n"} {
		fs, _ = checktest.Findings(t, "pipefail-sigpipe", strict+script, "")
		if len(fs) != 1 || !strings.Contains(fs[0].Message, "never stops writing, so it gets SIGPIPE, and pipefail fails the pipeline; ignore its status on purpose: { ") {
			t.Errorf("findings = %+v", fs)
		}
	}
	fs, _ = checktest.Findings(t, "pipefail-sigpipe", strict+"lines=$(yes | head -n 5)\n", "")
	if f := fs[0]; f.Message != "head stops reading after its first lines: yes never stops writing, so it gets SIGPIPE, and pipefail fails the pipeline; ignore its status on purpose: { yes … || true; } | head" {
		t.Errorf("finding = %+v", f)
	}
}
