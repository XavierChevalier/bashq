package undefinedfunction

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestUndefinedFunction(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string // "path:line:function …", "" for none
	}{
		// Reported.
		{"typo in a call of the project's namespace", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::switch() { :; }\ndeploy::swtich\n",
		}, "a.sh:3:(top level)"},
		{"call in a function, of a name no file defines", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() {\n  deploy::rollback\n}\n",
		}, "a.sh:3:deploy::main"},
		{"namespace defined in another file", map[string]string{
			"lib/log.sh": "log::info() { :; }\n",
			"run.sh":     "#!/bin/bash\nsource \"$(dirname \"$0\")/lib/log.sh\"\nlog::warn hello\n",
		}, "run.sh:3:(top level)"},
		{"source through the script's directory and ..", map[string]string{
			"lib/log.sh": "log::info() { :; }\n",
			"bin/run.sh": "#!/bin/bash\nsource \"${BASH_SOURCE%/*}/../lib/log.sh\"\nlog::warn hello\n",
		}, "bin/run.sh:3:(top level)"},
		{"nested namespace", map[string]string{
			"a.sh": "#!/bin/bash\nnet::http::get() { :; }\nnet::http::post\n",
		}, "a.sh:3:(top level)"},
		{"handler of a trap", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() { :; }\ntrap 'rm -f \"$tmp\"; deploy::cleanup' EXIT\n",
		}, "a.sh:3:(top level)"},
		{"handler of a trap set with expansions", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() {\n  trap \"deploy::cleanup $tmp\" EXIT\n}\n",
		}, "a.sh:3:deploy::main"},
		{"callback run by a function of the project", map[string]string{
			"a.sh": "#!/bin/bash\nretry() {\n  local tries=$1\n  shift\n  for ((i = 0; i < tries; i++)); do\n    \"$@\" && return 0\n  done\n  return 1\n}\ndeploy::fetch() { :; }\nretry 3 deploy::fecth\n",
		}, "a.sh:11:(top level)"},
		{"callback run as $2", map[string]string{
			"a.sh": "#!/bin/bash\nwith_lock() {\n  flock \"$1\" true\n  \"$2\"\n}\ndeploy::run() { :; }\nwith_lock /tmp/x deploy::rnu\n",
		}, "a.sh:7:(top level)"},
		{"code of a static eval", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::run() { :; }\neval 'deploy::setup'\n",
		}, "a.sh:3:(top level)"},
		{"eval set -- of getopt's output defines nothing", map[string]string{
			"a.sh": "#!/bin/bash\neval set -- \"$(getopt -o v -- \"$@\")\"\ndeploy::run() { :; }\ndeploy::rnu\n",
		}, "a.sh:4:(top level)"},
		{"a $( … ) inside eval'd code is a value, not code", map[string]string{
			"a.sh": "#!/bin/bash\neval \"wrap() { $(printf %q \"$bin\") \\\"\\$@\\\"; }\"\ndeploy::run() { :; }\ndeploy::rnu\n",
		}, "a.sh:4:(top level)"},
		{"the script sourcing itself adds nothing", map[string]string{
			"a.sh": "#!/bin/bash\n[[ -n ${again:-} ]] || source \"$0\"\ndeploy::run() { :; }\ndeploy::rnu\n",
		}, "a.sh:4:(top level)"},
		{"a library is checked when one file that sources it is", map[string]string{
			"lib/calc.sh":  "calc::add() { :; }\ncalc::double() { calc::ad \"$1\" \"$1\"; }\n",
			"bin/calc":     "#!/bin/bash\nsource \"$(dirname \"$0\")/../lib/calc.sh\"\ncalc::double 2\n",
			"calc.test.sh": "#!/bin/bash\nsource \"$BASHX_LIB/bashx.sh\"\nsource lib/calc.sh\ncalc::sub 1 2\n",
		}, "lib/calc.sh:2:calc::double"},

		// Not reported.
		{"defined in another file", map[string]string{
			"lib/log.sh": "log::info() { :; }\nlog::warn() { :; }\n",
			"run.sh":     "#!/bin/bash\nsource lib/log.sh\nlog::warn hello\n",
		}, ""},
		{"defined in a branch, or in a function", map[string]string{
			"a.sh": "#!/bin/bash\nif [[ $OSTYPE == darwin* ]]; then\n  os::open() { open \"$1\"; }\nfi\nos::setup() {\n  os::copy() { cp \"$1\" \"$2\"; }\n}\nos::open x\nos::copy a b\n",
		}, ""},
		{"name without ::", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy_switch() { :; }\ndeploy_swtich\n",
		}, ""},
		{"namespace of a library not analysed", map[string]string{
			"calc.sh":      "calc::add() { :; }\n",
			"calc.test.sh": "#!/bin/bash\nsource calc.sh\ntest_add() { :; }\ntest::cases test_add <<'EOF'\n1 2\nEOF\nmock::calls curl\n",
		}, ""},
		{"name built at run time", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::build() { :; }\n\"deploy::$1\"\ndeploy::\"$action\"\n",
		}, ""},
		{"call checked for existence first", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() {\n  if declare -F deploy::pre_hook >/dev/null; then deploy::pre_hook; fi\n  [[ $(type -t deploy::post_hook) == function ]] && deploy::post_hook\n}\n",
		}, ""},
		{"name written as an argument or in a string", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() { :; }\nmock deploy::fetch <<'EOF'\necho ok\nEOF\ndeploy::fetch\nregister 'deploy::build'\ndeploy::build\n",
		}, ""},
		{"functions a string defines at run time", map[string]string{
			"a.sh": "#!/bin/bash\nconfig::load() { :; }\nfor k in host port; do\n  eval \"config::get_${k}() { echo \\\"\\$CONFIG_${k}\\\"; }\"\n  eval \"function config::set_${k} { CONFIG_${k}=\\$1; }\"\ndone\nconfig::get_host\nconfig::set_port 80\n",
		}, ""},
		{"file that sources a file not analysed", map[string]string{
			"a.sh": "#!/bin/bash\nsource \"$HOME/.deployrc\"\ndeploy::main() { :; }\ndeploy::pre_hook\n",
		}, ""},
		{"file that sources a library that sources a file not analysed", map[string]string{
			"lib/plugins.sh": "for f in plugins/*.sh; do source \"$f\"; done\nplugins::list() { :; }\n",
			"run.sh":         "#!/bin/bash\nsource lib/plugins.sh\nplugins::deploy\n",
		}, ""},
		{"library that only such files source", map[string]string{
			"tests/helpers.sh": "test::make_repo() {\n  local dir\n  dir=\"$(test::tmp_dir)\"\n  git init -q \"$dir\"\n}\n",
			"tests/a.test.sh":  "#!/bin/bash\nsource \"$BASHX_LIB/bashx.sh\"\nsource \"$(dirname \"$0\")/helpers.sh\"\ntest_init() { test::make_repo; }\n",
		}, ""},
		{"file that evals a command's output", map[string]string{
			"a.sh": "#!/bin/bash\neval \"$(deployctl init bash)\"\ndeploy::main() { :; }\ndeploy::login\n",
		}, ""},
		{"alias", map[string]string{
			"a.sh": "#!/bin/bash\nshopt -s expand_aliases\nalias deploy::log='logger -t deploy'\ndeploy::main() { :; }\ndeploy::log start\n",
		}, ""},
		{"command_not_found_handle runs instead", map[string]string{
			"a.sh": "#!/bin/bash\ncommand_not_found_handle() { load_function \"$1\" && \"$@\"; }\ndeploy::main() { :; }\ndeploy::lazy\n",
		}, ""},
		{"sudo, xargs and timeout run programs, not functions", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() { :; }\nsudo deploy::swtich\nfind . | xargs deploy::clean\ntimeout 5 deploy::wait\n",
		}, ""},
		{"callback of a function that shifts in a loop", map[string]string{
			"a.sh": "#!/bin/bash\nrun() {\n  while [[ $1 == -* ]]; do shift; done\n  \"$@\"\n}\ndeploy::main() { :; }\nrun -q deploy::stpe\n",
		}, ""},
		{"trap reset, and trap printed", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() { :; }\ntrap - EXIT\ntrap -p deploy::x\n",
		}, ""},
		{"call in a comment", map[string]string{
			"a.sh": "#!/bin/bash\ndeploy::main() { :; }\n# deploy::swtich\n",
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := checktest.ProjectFindings(t, "undefined-function", tc.files, ""); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}

	fs, _ := checktest.ProjectFindings(t, "undefined-function", map[string]string{
		"a.sh": "#!/bin/bash\ndeploy::switch() { :; }\ndeploy::main() {\n  deploy::swtich \"$1\"\n}\n",
	}, "")
	if len(fs) != 1 {
		t.Fatalf("findings = %+v", fs)
	}
	if f := fs[0]; f.Line != 4 || f.Col != 3 || f.Severity != "warning" ||
		f.Message != "deploy::swtich is not defined in any file: the call fails with command not found; did you mean deploy::switch?" {
		t.Errorf("finding = %+v", f)
	}
	// Without a name close enough, no suggestion.
	fs, _ = checktest.ProjectFindings(t, "undefined-function", map[string]string{
		"a.sh": "#!/bin/bash\ndeploy::switch() { :; }\ndeploy::rollback\n",
	}, "")
	if len(fs) != 1 || fs[0].Message != "deploy::rollback is not defined in any file analysed: the call fails with command not found" {
		t.Errorf("findings = %+v", fs)
	}
	// In a trap string, the finding points at the name.
	fs, _ = checktest.ProjectFindings(t, "undefined-function", map[string]string{
		"a.sh": "#!/bin/bash\ndeploy::main() { :; }\ntrap 'echo bye; deploy::cleanup' EXIT\n",
	}, "")
	if len(fs) != 1 || fs[0].Line != 3 || fs[0].Col != 17 {
		t.Errorf("findings = %+v", fs)
	}
}

func TestUndefinedFunctionDistance(t *testing.T) {
	for _, tc := range []struct {
		a, b         string
		edits, swaps int
	}{
		{"deploy::switch", "deploy::switch", 0, 0},
		{"deploy::swtich", "deploy::switch", 2, 1},
		{"calc::ad", "calc::add", 1, 1},
		{"log::wran", "log::run", 2, 2},
		{"", "abc", 3, 3},
	} {
		if got := undefinedFunctionDistance(tc.a, tc.b, false); got != tc.edits {
			t.Errorf("distance(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.edits)
		}
		if got := undefinedFunctionDistance(tc.a, tc.b, true); got != tc.swaps {
			t.Errorf("distance with swaps(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.swaps)
		}
	}
	defined := map[string]bool{"log::run": true, "log::warn": true, "log::info": true, "net::warn": true}
	for name, want := range map[string]string{
		"log::wran":  "log::warn", // a swap is closer than run, as many edits away
		"log::inof":  "log::info",
		"log::trace": "",
	} {
		if got := undefinedFunctionClosest(name, "log", defined); got != want {
			t.Errorf("closest(%q) = %q, want %q", name, got, want)
		}
	}
}
