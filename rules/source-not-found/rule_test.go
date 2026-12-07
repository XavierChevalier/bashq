package sourcenotfound

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/XavierChevalier/bashq/internal/check"
	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSourceNotFound(t *testing.T) {
	// The script is a.sh, alone in its directory.
	checktest.Cases(t, "source-not-found", "", []checktest.Case{
		{"BASH_SOURCE%/* to a missing file", "source \"${BASH_SOURCE%/*}/lib/log.sh\"\n", "1:(top level)"},
		{"BASH_SOURCE[0]%/* and the dot command", ". \"${BASH_SOURCE[0]%/*}/log.sh\"\n", "1:(top level)"},
		{"dirname of BASH_SOURCE[0]", "source \"$(dirname \"${BASH_SOURCE[0]}\")/log.sh\"\n", "1:(top level)"},
		{"dirname of $BASH_SOURCE", "source \"$(dirname \"$BASH_SOURCE\")/log.sh\"\n", "1:(top level)"},
		{"dirname of $0 in a script", "#!/bin/bash\nsource \"$(dirname \"$0\")/log.sh\"\n", "2:(top level)"},
		{"${0%/*} in a script", "#!/bin/bash\nsource \"${0%/*}/log.sh\"\n", "2:(top level)"},
		{"$0 without a shebang may be the script that sources the file", "source \"$(dirname \"$0\")/log.sh\"\n", ""},
		{"cd and pwd", "source \"$(cd \"$(dirname \"${BASH_SOURCE[0]}\")\" && pwd)/log.sh\"\n", "1:(top level)"},
		{"cd -- with redirections and pwd -P", "source \"$(cd -- \"$(dirname -- \"${BASH_SOURCE[0]}\")\" &>/dev/null && pwd -P)/log.sh\"\n", "1:(top level)"},
		{"cd || exit; pwd", "source \"$(cd \"${BASH_SOURCE%/*}\" || exit; pwd)/log.sh\"\n", "1:(top level)"},
		{"realpath and readlink -f", "#!/bin/bash\nsource \"$(dirname \"$(realpath \"$0\")\")/a.sh\"\nsource \"$(dirname \"$(readlink -f \"${BASH_SOURCE[0]}\")\")/log.sh\"\n", "3:(top level)"},
		{"the file exists", "source \"${BASH_SOURCE%/*}/a.sh\"\nsource \"$(dirname \"${BASH_SOURCE[0]}\")/a.sh\"\n", ""},
		{"the anchor quoted apart", "source \"$(dirname \"${BASH_SOURCE[0]}\")\"/log.sh\n", "1:(top level)"},
		{"the script's path used as a directory", "source \"${BASH_SOURCE[0]}/log.sh\"\n", "1:(top level)"},
		{"variable set once at the top level", "SCRIPT_DIR=\"$(cd \"$(dirname \"${BASH_SOURCE[0]}\")\" && pwd)\"\nsource \"$SCRIPT_DIR/lib/log.sh\"\n", "2:(top level)"},
		{"readonly variable in braces", "readonly HERE=\"${BASH_SOURCE%/*}\"\nsource \"${HERE}/lib/log.sh\"\n", "2:(top level)"},
		{"variable built from another", "HERE=\"${BASH_SOURCE%/*}\"\nLIB=\"$HERE/lib\"\nsource \"$LIB/log.sh\"\n", "3:(top level)"},
		{"variable used in a function of a script", "#!/bin/bash\nHERE=\"${BASH_SOURCE%/*}\"\nload() {\n  source \"$HERE/log.sh\"\n}\n", "4:load"},
		{"in a library, the caller may set the variable again", "HERE=\"${BASH_SOURCE%/*}\"\nload() {\n  source \"$HERE/log.sh\"\n}\n", ""},
		{"local variable of the same function", "main() {\n  local dir\n  dir=\"$(dirname \"${BASH_SOURCE[0]}\")\"\n  source \"$dir/log.sh\"\n}\n", "4:main"},
		{"variable from the environment", "source \"$LIB_DIR/log.sh\"\n", ""},
		{"variable assigned twice", "DIR=\"${BASH_SOURCE%/*}\"\nDIR=/opt/app\nsource \"$DIR/log.sh\"\n", ""},
		{"variable assigned in a branch", "if [[ -z ${DIR:-} ]]; then DIR=\"${BASH_SOURCE%/*}\"; fi\nsource \"$DIR/log.sh\"\n", ""},
		{"variable used before its assignment", "source \"$DIR/log.sh\"\nDIR=\"${BASH_SOURCE%/*}\"\n", ""},
		{"variable with a default from the environment", "DIR=\"${DIR:-$(cd \"$(dirname \"${BASH_SOURCE[0]}\")\" && pwd)}\"\nsource \"$DIR/log.sh\"\n", ""},
		{"a local of another function shadows it", "DIR=\"${BASH_SOURCE%/*}\"\nf() {\n  local DIR\n  source \"$DIR/log.sh\"\n}\n", ""},
		{"variable read from input", "DIR=\"${BASH_SOURCE%/*}\"\nread -r DIR\nsource \"$DIR/log.sh\"\n", ""},
		{"another expansion in the path", "source \"${BASH_SOURCE%/*}/lib/${name}.sh\"\n", ""},
		{"a glob", "source \"${BASH_SOURCE%/*}\"/lib/*.sh\n", ""},
		{"a relative path", "source lib/log.sh\n. ./log.sh\n", ""},
		{"an absolute path", "source /etc/app/log.sh\n", ""},
		{"a process substitution", "source <(cat log.sh)\n", ""},
		{"BASH_SOURCE[1] is the caller", "source \"${BASH_SOURCE[1]%/*}/log.sh\"\n", ""},
		{"%% cuts at the first slash", "source \"${BASH_SOURCE%%/*}/log.sh\"\n", ""},
		{"tested first", "[[ -f \"${BASH_SOURCE%/*}/log.sh\" ]] && source \"${BASH_SOURCE%/*}/log.sh\"\n", ""},
		{"tested in an if, through a variable", "f=\"${BASH_SOURCE%/*}/log.sh\"\nif [ -r \"$f\" ]; then\n  . \"$f\"\nfi\n", ""},
		{"its directory tested", "[[ -d \"${BASH_SOURCE%/*}/lib\" ]] && source \"${BASH_SOURCE%/*}/lib/log.sh\"\n", ""},
		{"downloaded by the script", "DIR=\"${BASH_SOURCE%/*}\"\ncurl -fsSo \"$DIR/log.sh\" https://x\nsource \"$DIR/log.sh\"\n", ""},
		{"written by a redirection", "./configure > env.sh\nsource \"${BASH_SOURCE%/*}/env.sh\"\n", ""},
		{"named in a message only", "echo \"loading $LIB/log.sh\"\nsource \"${BASH_SOURCE%/*}/log.sh\"\n", "2:(top level)"},
		{"failure ignored", "source \"${BASH_SOURCE%/*}/log.sh\" || true\n", ""},
		{"errors silenced", "source \"${BASH_SOURCE%/*}/log.sh\" 2>/dev/null\n", ""},
		{"status tested", "if ! source \"${BASH_SOURCE%/*}/log.sh\"; then echo no; fi\nsource \"${BASH_SOURCE%/*}/log.sh\" && log ok\n", ""},
		{"exit on failure still fails", "source \"${BASH_SOURCE%/*}/log.sh\" || exit 1\n", "1:(top level)"},
		{"behind a flag, still read when it is set", "[[ -n ${DEBUG:-} ]] && source \"${BASH_SOURCE%/*}/debug.sh\"\n", "1:(top level)"},
		{"a hidden file", "source \"${BASH_SOURCE%/*}/.env\"\nsource \"${BASH_SOURCE%/*}/.venv/bin/activate\"\n", ""},
		{"a virtualenv", "source \"${BASH_SOURCE%/*}/venv/bin/activate\"\n", ""},
		{"builtin and a backslash", "builtin source \"${BASH_SOURCE%/*}/log.sh\"\n\\. \"${BASH_SOURCE%/*}/log.sh\"\n", "1:(top level) 2:(top level)"},
		{"source --", "source -- \"${BASH_SOURCE%/*}/log.sh\"\n", "1:(top level)"},
		{"in a function", "load() {\n  source \"${BASH_SOURCE%/*}/log.sh\"\n}\n", "2:load"},
	})
	fs, _ := checktest.Findings(t, "source-not-found", "#!/bin/bash\nmain() {\n  source \"$(dirname \"$0\")/lib/log.sh\"\n}\n", "")
	if f := fs[0]; f.Line != 3 || f.Col != 3 || f.Severity != "warning" ||
		f.Message != "lib/log.sh is sourced from the script's directory but does not exist: the script fails at this line; fix the path" {
		t.Errorf("finding = %+v", f)
	}
}

// sourceNotFoundFindings runs source-not-found on a project, after setup
// (for what project cannot write: empty directories, links), and returns
// its findings as "path:line:function".
func sourceNotFoundFindings(t *testing.T, files map[string]string, setup func() error, paths ...string) string {
	t.Helper()
	checktest.Project(t, files)
	if setup != nil {
		if err := setup(); err != nil {
			t.Fatal(err)
		}
	}
	r, err := check.Run(check.Options{Config: checktest.Config(t, "shellcheck: {enabled: never}\n"), Paths: paths, Only: []string{"source-not-found"}})
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, f := range r.New {
		parts = append(parts, fmt.Sprintf("%s:%d:%s", f.Path, f.Line, f.Function))
	}
	return strings.Join(parts, " ")
}

func TestSourceNotFoundProject(t *testing.T) {
	repo := map[string]string{".git/HEAD": "ref: refs/heads/main\n", "lib/log.sh": "log() { :; }\n"}
	with := func(files map[string]string) map[string]string {
		for k, v := range repo {
			files[k] = v
		}
		return files
	}
	cases := []struct {
		name  string
		files map[string]string
		setup func() error
		paths []string
		want  string
	}{
		{"from another directory, with ..", with(map[string]string{
			"scripts/deploy.sh": "#!/bin/bash\nsource \"$(dirname \"$0\")/../lib/log.sh\"\nsource \"$(dirname \"$0\")/../lib/net.sh\"\n",
		}), nil, []string{"."}, "scripts/deploy.sh:3:(top level)"},
		{"the root of the repository from pwd", with(map[string]string{
			"scripts/ci/build.sh": "ROOT=\"$(cd \"$(dirname \"${BASH_SOURCE[0]}\")/../..\" && pwd)\"\nsource \"$ROOT/lib/log.sh\"\nsource \"$ROOT/lib/net.sh\"\nsource \"$(dirname \"$ROOT\")/elsewhere.sh\"\n",
		}), nil, []string{"."}, "scripts/ci/build.sh:3:(top level)"},
		{"a sourced file sets the variable again", with(map[string]string{
			"run.sh":         "#!/bin/bash\nSCRIPT_DIR=\"$(cd \"$(dirname \"$0\")\" && pwd)\"\nsource \"$SCRIPT_DIR/lib/common.sh\"\nsource \"$SCRIPT_DIR/helpers.sh\"\n",
			"lib/common.sh":  "SCRIPT_DIR=\"$(cd \"$(dirname \"${BASH_SOURCE[0]}\")\" && pwd)\"\n",
			"lib/helpers.sh": "help() { :; }\n",
		}), nil, []string{"."}, ""},
		{"a template next to it", with(map[string]string{
			"scripts/env.sh":             "source \"${BASH_SOURCE%/*}/config.sh\"\nsource \"${BASH_SOURCE%/*}/secrets.sh\"\n",
			"scripts/config.sh.example":  "X=1\n",
			"scripts/secrets.example.sh": "Y=1\n",
		}), nil, []string{"."}, ""},
		{"git-ignored", with(map[string]string{
			"scripts/gen.sh":     "source \"${BASH_SOURCE%/*}/../build/version.sh\"\nsource \"${BASH_SOURCE%/*}/local.sh\"\n",
			".gitignore":         "# generated\nbuild/\n",
			"scripts/.gitignore": "/local.sh\n",
		}), nil, []string{"."}, ""},
		{"in another repository", with(map[string]string{
			"scripts/sibling.sh": "source \"${BASH_SOURCE%/*}/../../other/lib.sh\"\n",
		}), nil, []string{"."}, ""},
		{"a submodule not checked out", with(map[string]string{
			"scripts/vendored.sh": "source \"${BASH_SOURCE%/*}/../vendor/bashx/lib/bashx.sh\"\n",
		}), func() error { return os.MkdirAll("vendor/bashx", 0o755) }, []string{"."}, ""},
		{"a link runs from its own directory", with(map[string]string{
			"scripts/deploy.sh": "#!/bin/bash\nsource \"$(dirname \"$0\")/../lib/net.sh\"\n",
		}), func() error {
			if err := os.MkdirAll("bin", 0o755); err != nil {
				return err
			}
			return os.Symlink("../scripts/deploy.sh", "bin/deploy")
		}, []string{"bin/deploy", "scripts/deploy.sh"}, "scripts/deploy.sh:2:(top level)"},
		{"code embedded in a workflow has no directory", with(map[string]string{
			".github/workflows/ci.yml": "on: push\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: |\n          source \"${BASH_SOURCE%/*}/missing.sh\"\n",
		}), nil, []string{"."}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sourceNotFoundFindings(t, tc.files, tc.setup, tc.paths...); got != tc.want {
				t.Errorf("findings = %q, want %q", got, tc.want)
			}
		})
	}
}
