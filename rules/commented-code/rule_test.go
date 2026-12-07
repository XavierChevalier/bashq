package commentedcode

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestCommentedCode(t *testing.T) {
	checktest.Cases(t, "commented-code", "", []checktest.Case{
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
