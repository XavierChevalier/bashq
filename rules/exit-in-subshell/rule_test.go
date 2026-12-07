package exitinsubshell

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestExitInSubshell(t *testing.T) {
	loop := "find . | while read -r f; do\n  exit 1\ndone\n"
	checktest.Cases(t, "exit-in-subshell", "", []checktest.Case{
		// A stage of a pipeline.
		{"exit in a loop fed by a pipe", loop + "deploy\n", "2:(top level)"},
		{"set -e: a failed last stage stops the script", "set -e\n" + loop + "deploy\n", ""},
		{"set -e in the shebang", "#!/bin/bash -e\n" + loop + "deploy\n", ""},
		{"set -e: exit 0 never stops the script", "set -e\nfind . | while read -r f; do\n  exit 0\ndone\ndeploy\n", "3:(top level)"},
		{"set -e: a failed first stage is lost without pipefail", "set -e\n{ build || exit 1; } | tee log\ndeploy\n", "2:(top level)"},
		{"set -eo pipefail: a failed first stage fails the pipeline", "set -eo pipefail\n{ build || exit 1; } | tee log\ndeploy\n", ""},
		{"pipefail without set -e: nothing stops", "set -o pipefail\n{ build || exit 1; } | tee log\ndeploy\n", "2:(top level)"},
		{"lastpipe runs the last stage in the script's shell", "shopt -s lastpipe\n" + loop + "deploy\n", ""},
		{"lastpipe: an earlier stage is still a subshell", "shopt -s lastpipe\n{ build || exit 1; } | tee log\ndeploy\n", "2:(top level)"},
		{"a middle stage", "set -e\na | { b || exit 1; } | c\nd\n", "2:(top level)"},
		{"|& is a pipe too", "a |& while read -r l; do exit 1; done\nb\n", "1:(top level)"},
		{"pipeline tested with ||", "find . | while read -r f; do\n  exit 1\ndone || exit 1\ndeploy\n", ""},
		{"pipeline in an if condition", "if find . | while read -r f; do exit 1; done; then\n  deploy\nfi\nnext\n", ""},
		{"negated pipeline", "! find . | while read -r f; do exit 1; done\nnext\n", ""},
		{"exit 0 followed by ||: success goes on", "find . | while read -r f; do\n  exit 0\ndone || exit 1\ndeploy\n", "2:(top level)"},
		{"pipeline at the end of the script", "deploy\n" + loop, ""},
		{"pipeline last in an if at the end of the script", "if [[ -d . ]]; then\n  " + "find . | while read -r f; do exit 1; done\nfi\n", ""},
		{"pipeline in a loop body is never last", "for d in a b; do\n  find \"$d\" | while read -r f; do exit 1; done\ndone\n", "2:(top level)"},
		{"$? read on the next line", loop + "rc=$?\n", ""},
		{"PIPESTATUS read on the next line", loop + "codes=(\"${PIPESTATUS[@]}\")\n", ""},
		{"pipeline in the background", "find . | while read -r f; do exit 1; done &\nwait \"$!\"\n", ""},
		{"set -e does not reach a command substitution", "set -e\nout=$(a | while read -r l; do exit 1; done; echo more)\n", "2:(top level)"},
		{"inherit_errexit: the substitution fails, then the assignment", "set -e\nshopt -s inherit_errexit\nout=$(a | while read -r l; do exit 1; done; echo more)\nnext\n", ""},
		{"status carried out of an outer subshell", "(\n  a | while read -r l; do exit 1; done\n) || exit\nnext\n", ""},
		{"exit at the end of main, called last", "main() {\n  echo start\n  " + "find . | while read -r f; do exit 1; done\n}\nmain \"$@\"\n", ""},
		{"exit at the end of a function tested by its caller", "check() {\n  find . | while read -r f; do exit 1; done\n}\ncheck || exit\ndeploy\n", ""},
		{"exit at the end of a function called plainly", "check() {\n  find . | while read -r f; do exit 1; done\n}\ncheck\ndeploy\n", "2:check"},
		{"exit at the end of a function the file never calls", "check() {\n  find . | while read -r f; do exit 1; done\n}\n", ""},
		{"exit in a function, mid-body", "f() {\n  find . | while read -r x; do exit 1; done\n  echo more\n}\nf\n", "2:f"},
		{"a stage written ( … ): a guard exit skips the rest", "a | ( read -r x || exit 1; echo \"$x\" )\nb\n", ""},
		{"a stage written ( … ): exit 0 leaves it early", "a | ( read -r x || exit 0 )\nb\n", ""},
		{"a stage written ( … ): a last exit is lost", "a | ( b; exit 1 ) | c\nd\n", "1:(top level)"},
		{"time pipeline", "time a | while read -r l; do exit 1; done\nb\n", "1:(top level)"},
		// return.
		{"return in a pipeline: the function goes on", "f() {\n  find . | while read -r x; do\n    return 1\n  done\n  echo more\n}\n", "3:f"},
		{"set -e does not make return work", "set -euo pipefail\nf() {\n  find . | while read -r x; do return 1; done\n  echo more\n}\n", "3:f"},
		{"return in a pipeline at the end of the function", "f() {\n  echo start\n  find . | while read -r x; do return 1; done\n}\n", ""},
		{"return in a pipeline tested with ||", "f() {\n  find . | while read -r x; do return 1; done || return\n  echo more\n}\n", ""},
		{"return 0 in a pipeline followed by || return 1", "f() {\n  find . | while read -r x; do return 0; done || return 1\n  echo more\n}\n", "2:f"},
		{"return in a lastpipe loop", "shopt -s lastpipe\nf() {\n  find . | while read -r x; do return 1; done\n  echo more\n}\n", ""},
		{"return in ( ), even a guard: the function goes on", "f() {\n  ( cd /x || return 1; make )\n  echo more\n}\n", "2:f"},
		{"return in ( ) at the end of the function", "f() {\n  echo start\n  ( cd /x || return 1; make )\n}\n", ""},
		{"function body is a subshell", "f() (\n  cd /x || return 1\n  make\n)\n", ""},
		{"return 0 in ( ): the function goes on", "f() {\n  ( [[ -d x ]] || return 0; make )\n  echo more\n}\n", "2:f"},
		{"return in $( )", "f() {\n  local x\n  x=$(cmd || return 1)\n  echo \"$x\"\n}\n", "3:f"},
		{"return in $( ) tested by || return", "f() {\n  local x\n  x=$(cmd || return 1) || return\n  echo \"$x\"\n}\n", ""},
		{"return in <( )", "f() {\n  diff <(sort a || return 1) b\n  echo more\n}\n", "2:f"},
		{"return at the top level: is the file sourced", "(return 0 2>/dev/null) && sourced=1\n(return 0 2>/dev/null; true)\necho \"${sourced:-}\"\n", ""},
		{"return in a function declared in the subshell", "f() {\n  ( g() { return 1; }; g; echo more )\n  echo more\n}\n", ""},
		{"return in a function body", "f() {\n  [[ -n $1 ]] || return 1\n  echo more\n}\n", ""},
		// $( … ).
		{"exit in $( ) without set -e", "x=$(cmd || exit 1)\necho \"$x\"\n", "1:(top level)"},
		{"set -e: a plain assignment stops the script", "set -e\nx=$(cmd || exit 1)\necho \"$x\"\n", ""},
		{"set -e: the assignment of an array", "set -e\nx=( $(cmd || exit 1) )\necho \"${x[@]}\"\n", ""},
		{"set -e: local masks the status", "set -e\nf() {\n  local x=$(cmd || exit 1)\n  echo \"$x\"\n}\n", "3:f"},
		{"set -e: readonly and export mask the status", "set -e\nreadonly a=$(cmd || exit 1)\nexport b=$(cmd || exit 1)\necho\n", "2:(top level) 3:(top level)"},
		{"set -e: an argument loses the status", "set -e\necho \"$(cmd || exit 1)\"\necho done\n", "2:(top level)"},
		{"set -e: a prefix assignment loses the status", "set -e\nx=$(cmd || exit 1) run\necho done\n", "2:(top level)"},
		{"assignment tested by || exit", "x=$(cmd || exit 1) || exit\necho \"$x\"\n", ""},
		{"assignment in an if condition", "if ! x=$(cmd || exit 1); then\n  exit 1\nfi\n", ""},
		{"exit 0 in $( ) leaves it early", "x=$(if [[ -f c ]]; then cat c; exit 0; fi; compute)\necho \"$x\"\n", ""},
		{"a guard exit skips the rest of $( )", "x=$(cd d || exit 1; pwd)\necho \"$x\"\n", ""},
		{"backquotes", "x=`cmd || exit 1`\necho \"$x\"\n", "1:(top level)"},
		{"$( ) in a for list", "set -e\nfor f in $(ls || exit 1); do echo \"$f\"; done\necho done\n", "2:(top level)"},
		// ( … ).
		{"exit in ( ) whose status is ignored", "[[ -f x ]] || ( echo missing >&2; exit 1 )\necho go\n", "1:(top level)"},
		{"set -e: a failed ( ) stops the script", "set -e\n[[ -f x ]] || ( echo missing >&2; exit 1 )\necho go\n", ""},
		{"( exit 3 ) sets $?", "( exit 3 )\nif (exit 1); then :; fi\necho done\n", ""},
		{"( ) tested by &&", "( make || exit 1 ) && echo ok\necho go\n", ""},
		{"( ) in a condition", "if ( make || exit 1 ); then\n  echo ok\nfi\necho go\n", ""},
		{"$? read after the ( )", "( make || exit 1 )\nrc=$?\n", ""},
		{"( ) at the end of the script", "echo start\n( make || exit 1 )\n", ""},
		{"exit 0 in ( ) leaves it early", "( [[ -f x ]] || exit 0; make )\necho go\n", ""},
		{"set -e: a ( ) left of || in a block is lost", "set -e\n{ ( make || exit 1 ); echo more; } || true\necho go\n", "2:(top level)"},
		{"exit at the end of an if in ( )", "( if ! make; then\n  echo failed >&2\n  exit 1\nfi )\necho go\n", "3:(top level)"},
		{"a guard exit skips the rest of ( )", "( cd x || exit 1; make )\necho go\n", ""},
		{"a guard exit in a loop over directories", "for d in */; do\n  ( cd \"$d\" || exit; git pull )\ndone\necho go\n", ""},
		{"an exit in a loop in ( ) skips the rest", "( for f in *; do [[ -r $f ]] || exit 1; done )\necho go\n", ""},
		{"die that does not die", "die() ( echo \"$1\" >&2; exit 1 )\nmain() {\n  die oops\n  echo more\n}\nmain\n", "1:die"},
		// <( … ).
		{"exit in <( )", "set -e\nwhile read -r l; do echo \"$l\"; done < <(cmd || exit 1)\necho done\n", "2:(top level)"},
		{"a guard exit skips the rest of <( )", "diff <(cd a || exit 1; ls) b\necho done\n", ""},
		{"exit in >( )", "tee >(gzip > log.gz || exit 1) < in\necho done\n", "1:(top level)"},
		// Not in a subshell, or not seen.
		{"exit in a function, not in a subshell", "f() {\n  exit 1\n}\nf\n", ""},
		{"exit in a function called from a pipeline", "f() { exit 1; }\nfind . | f\nnext\n", ""},
		{"exit in a string or a heredoc", "bash -c 'exit 1' | cat\nssh h <<'EOF'\nexit 1\nEOF\nnext\n", ""},
		{"exit in a coproc", "coproc { work || exit 1; }\nwait\n", ""},
		{"exit in ( ) in the background", "( work || exit 1 ) &\nwait \"$!\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "exit-in-subshell", loop+"deploy\n", "")
	if f := fs[0]; f.Col != 3 || f.Severity != "warning" ||
		f.Message != "exit in a pipeline only ends the subshell of this stage: the script goes on; run the loop in this shell: done < <(…) instead of a pipe" {
		t.Errorf("finding = %+v", f)
	}
	for script, want := range map[string]string{
		"a | { b || exit 1; } | c\nd\n":                      "exit in a pipeline only ends the subshell of this stage: the script goes on; set -o pipefail and test the pipeline's status: … || exit",
		"f() {\n  ( cd x || return 1; make )\n  echo\n}\n":   "return in ( … ) only ends the subshell: f goes on; group with { …; } instead, or test its status: ( … ) || return",
		"echo \"$(cmd || exit 1)\"\necho\n":                  "exit in $( … ) only ends the command substitution: the script goes on; assign it alone and test it: x=$(…) || exit",
		"f() {\n  diff <(sort a || return 1) b\n  echo\n}\n": "return in <( … ) only ends the process substitution, whose status is lost: f goes on; run the command first and test its status",
		"f() {\n  a | { b || return 1; }\n  echo\n}\n":       "return in a pipeline only ends the subshell of this stage: f goes on; test the pipeline's status: … || return",
		"[[ -f x ]] || ( echo missing >&2; exit 1 )\necho\n": "exit in ( … ) only ends the subshell: the script goes on; group with { …; } instead, or test its status: ( … ) || exit",
	} {
		fs, _ := checktest.Findings(t, "exit-in-subshell", script, "")
		if len(fs) != 1 || fs[0].Message != want {
			t.Errorf("%q: findings = %+v, want %q", script, fs, want)
		}
	}
}
