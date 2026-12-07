package trapoverwritten

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestTrapOverwritten(t *testing.T) {
	checktest.Cases(t, "trap-overwritten", "", []checktest.Case{
		{"two traps on EXIT at the top level", "trap 'rm -rf \"$tmp\"' EXIT\necho work\ntrap 'kill \"$pid\"' EXIT\n", "3:(top level)"},
		{"a helper replaces the top-level trap", "tmp=$(mktemp -d)\ntrap 'rm -rf \"$tmp\"' EXIT\nstart_server() {\n  server &\n  pid=$!\n  trap 'kill \"$pid\"' EXIT\n}\nstart_server\n", "6:start_server"},
		{"a helper called before the top-level trap", "setup() {\n  trap 'rm -rf \"$tmp\"' EXIT\n}\nsetup\ntrap 'kill \"$pid\"' EXIT\n", "5:(top level)"},
		{"a function replaces the trap of its caller", "start_server() {\n  trap 'kill \"$pid\"' EXIT\n}\nmain() {\n  trap 'rm -rf \"$tmp\"' EXIT\n  start_server\n}\nmain\n", "2:start_server"},
		{"two helpers called one after the other", "make_tmp() { trap 'rm -rf \"$tmp\"' EXIT; }\nstart_server() { trap 'kill \"$pid\"' EXIT; }\nmake_tmp\nstart_server\n", "2:start_server"},
		{"two functions the file never calls together", "build() { trap 'rm -rf \"$tmp\"' EXIT; }\ndeploy() { trap 'rm -rf \"$dir\"' EXIT; }\n", ""},
		{"functions called from two branches of a case", "build() { trap 'rm -rf \"$tmp\"' EXIT; }\ndeploy() { trap 'rm -rf \"$dir\"' EXIT; }\ncase \"$1\" in\n  build) build ;;\n  deploy) deploy ;;\nesac\n", ""},
		{"two branches of an if", "if [[ -n $server ]]; then\n  trap 'kill \"$pid\"' EXIT\nelif [[ -n $lock ]]; then\n  trap 'rm -f \"$lock\"' EXIT\nelse\n  trap 'rm -rf \"$tmp\"' EXIT\nfi\n", ""},
		{"a trap after an if replaces the one in it", "if [[ -n $server ]]; then\n  trap 'kill \"$pid\"' EXIT\nfi\ntrap 'rm -rf \"$tmp\"' EXIT\n", "4:(top level)"},
		{"a trap in an if replaces the one before it", "trap 'rm -rf \"$tmp\"' EXIT\nif [[ -n $server ]]; then\n  trap 'kill \"$pid\"' EXIT\nfi\n", "3:(top level)"},
		{"a branch that returns", "run() {\n  if [[ $1 == serve ]]; then\n    trap 'kill \"$pid\"' EXIT\n    return\n  fi\n  trap 'rm -rf \"$tmp\"' EXIT\n}\n", ""},
		{"a branch that returns, then the caller sets a trap", "run() {\n  if [[ $1 == serve ]]; then\n    trap 'kill \"$pid\"' EXIT\n    return\n  fi\n}\nrun serve\ntrap 'rm -rf \"$tmp\"' EXIT\n", "8:(top level)"},
		{"a branch that exits", "if [[ $1 == serve ]]; then\n  trap 'kill \"$pid\"' EXIT\n  serve\n  exit 0\nfi\ntrap 'rm -rf \"$tmp\"' EXIT\n", ""},
		{"a branch that calls a function that exits", "die() {\n  echo \"$*\" >&2\n  exit 1\n}\ncase $1 in\n  serve) trap 'kill \"$pid\"' EXIT; die 'not here' ;;\nesac\ntrap 'rm -rf \"$tmp\"' EXIT\n", ""},
		{"the two sides of a || are alternatives", "[[ -n $pid ]] && trap 'kill \"$pid\"' EXIT || trap 'rm -f \"$lock\"' EXIT\n", ""},
		{"reset in between", "trap 'rm -rf \"$tmp\"' EXIT\ntrap - EXIT\ntrap 'kill \"$pid\"' EXIT\n", ""},
		{"ignore in between", "trap 'echo stop' INT\ntrap '' INT\ntrap 'kill \"$pid\"' INT\n", ""},
		{"a signal alone resets it", "trap 'echo stop' INT\ntrap INT\ntrap 'kill \"$pid\"' INT\n", ""},
		{"numbers alone reset them", "trap 'echo stop' INT TERM\ntrap 2 15\ntrap 'kill \"$pid\"' INT\n", ""},
		{"a reset in a function never called", "trap 'rm -rf \"$tmp\"' EXIT\nquiet() { trap - EXIT; }\ntrap 'kill \"$pid\"' EXIT\n", "3:(top level)"},
		{"the same handler set again", "trap cleanup EXIT\nf() { trap 'cleanup' EXIT; }\nf\ntrap \"cleanup\" EXIT\n", ""},
		{"the same handler, quoted otherwise", "trap 'rm -rf \"$tmp\"' EXIT\nf() { trap \"rm -rf ${tmp};\" EXIT; }\nf\n", ""},
		{"the new handler calls the old one", "trap cleanup EXIT\ntrap 'kill \"$pid\"; cleanup' EXIT\n", ""},
		{"the new handler calls a function that calls the old one", "stop() {\n  kill \"$pid\"\n  cleanup\n}\ntrap cleanup EXIT\ntrap stop EXIT\n", ""},
		{"the new handler keeps part of the old one", "trap 'rm -rf \"$tmp\"; kill \"$pid\"' EXIT\nwait \"$pid\"\ntrap 'rm -rf \"$tmp\"' EXIT\n", ""},
		{"a longer name is another function", "trap cleanup EXIT\ntrap my_cleanup EXIT\n", "2:(top level)"},
		{"the file reads the trap with trap -p", "trap 'rm -rf \"$tmp\"' EXIT\nprevious=$(trap -p EXIT)\ntrap 'kill \"$pid\"' EXIT\n", ""},
		{"chained with trap -p in the handler", "trap 'rm -rf \"$tmp\"' EXIT\ntrap \"true; $(trap -p EXIT | sed -E \"s/^trap -- '(.*)' EXIT$/\\1/\")\" EXIT\n", ""},
		{"trap -p of another signal", "trap 'rm -rf \"$tmp\"' EXIT\nprevious=$(trap -p INT)\ntrap 'kill \"$pid\"' EXIT\n", "3:(top level)"},
		{"a subshell has its own traps", "trap 'rm -rf \"$tmp\"' EXIT\n(\n  trap 'kill \"$pid\"' EXIT\n  serve\n)\nout=$(trap 'echo done' EXIT; date)\n", ""},
		{"a function run in a subshell, a pipeline or the background", "trap 'rm -rf \"$tmp\"' EXIT\nworker() { trap 'kill \"$child\"' EXIT; }\nworker &\nresult=$(worker)\nworker | tee log\n", ""},
		{"two traps in one subshell", "(\n  trap 'rm -rf \"$tmp\"' EXIT\n  trap 'kill \"$pid\"' EXIT\n)\n", "3:(top level)"},
		{"numbers, lower case and SIG name the same signal", "trap 'echo a' 2\ntrap 'echo b' SIGINT\ntrap 'echo c' int\ntrap 'echo d' 0\ntrap 'echo e' exit\n", "2:(top level) 3:(top level) 5:(top level)"},
		{"different signals", "trap cleanup EXIT\ntrap 'exit 130' INT\ntrap 'exit 143' TERM\ntrap 'echo failed' ERR\n", ""},
		{"one trap on several signals", "trap cleanup EXIT INT TERM\ntrap 'exit 130' INT\n", "2:(top level)"},
		{"one finding per trap", "trap 'echo a' EXIT\ntrap 'echo b' INT\ntrap 'echo c' EXIT INT\n", "3:(top level)"},
		{"a handler in a variable cannot be read", "trap \"$cleanup\" EXIT\ntrap 'rm -f x' EXIT\ntrap \"${on_exit}\" EXIT\n", ""},
		{"ERR", "trap 'echo failed' ERR\nf() { trap 'rollback' ERR; }\nf\n", "2:f"},
		{"two RETURN traps in one function", "f() {\n  trap 'rm -f \"$a\"' RETURN\n  trap 'popd' RETURN\n}\n", "3:f"},
		{"RETURN traps of functions called one after the other", "f() { trap 'rm -f \"$a\"' RETURN; }\ng() { trap 'popd' RETURN; }\nf\ng\n", ""},
		{"a function replaces the RETURN trap of its caller", "g() { trap 'popd' RETURN; }\nf() {\n  trap 'rm -f \"$a\"' RETURN\n  g\n}\n", "1:g"},
		{"DEBUG is not followed", "trap 'echo a' DEBUG\ntrap 'echo b' DEBUG\n", ""},
		{"two calls of one function are not compared", "f() {\n  if [[ $1 == a ]]; then trap 'echo a' EXIT; else trap 'echo b' EXIT; fi\n}\nf a\nf b\n", ""},
		{"a function the file does not call", "lib::serve() {\n  trap 'rm -rf \"$tmp\"' EXIT\n  serve &\n  trap 'kill \"$!\"' EXIT\n}\n", "4:lib::serve"},
		{"a handler changed for a while, then put back", "trap 'echo stopped; exit 130' INT\ntrap 'kill \"$pid\"; exit 130' INT\nwait \"$pid\"\ntrap 'echo stopped; exit 130' INT\n", ""},
		{"a function changes the handler of its caller for a while", "trap 'exit 130' INT\nread_name() {\n  trap 'echo; return 1' INT\n  read -r name\n  trap 'exit 130' INT\n}\nread_name\n", ""},
		{"a function run in $( … ) puts back the handler the file sets", "trap 'exit 130' INT\nask() {\n  trap 'echo; return 1' INT\n  read -r answer\n  trap 'exit 130' INT\n  echo \"$answer\"\n}\nname=$(ask)\n", ""},
		{"a trap in a loop", "for f in *.part; do\n  trap \"rm -f $f\" EXIT\ndone\n", ""},
		{"builtin trap and --", "trap -- 'echo a' EXIT\nbuiltin trap 'echo b' EXIT\n", "2:(top level)"},
		{"a function named trap wraps the builtin", "trap() { builtin trap \"$1\" \"$2\"; }\ntrap 'echo a' EXIT\ntrap 'echo b' EXIT\n", ""},
		{"recursion", "f() {\n  trap 'echo a' EXIT\n  f\n  g\n}\ng() {\n  f\n  trap 'echo b' EXIT\n}\n", "8:g"},
	})
	fs, _ := checktest.Findings(t, "trap-overwritten", "trap 'rm -rf \"$tmp\"' EXIT\nstart() {\n  trap 'kill \"$pid\"' EXIT\n}\nstart\n", "")
	if len(fs) != 1 {
		t.Fatalf("findings = %+v", fs)
	}
	if f := fs[0]; f.Line != 3 || f.Col != 3 || f.Severity != "warning" || f.Message != "this trap on EXIT replaces the one at line 1: its handler never runs; set one trap that calls both cleanups" {
		t.Errorf("finding = %+v", f)
	}
}
