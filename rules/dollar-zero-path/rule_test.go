package dollarzeropath

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDollarZeroPath(t *testing.T) {
	checktest.Cases(t, "dollar-zero-path", "", []checktest.Case{
		{"dirname of $0", "source \"$(dirname \"$0\")/lib.sh\"\n", "1:(top level)"},
		{"dirname -- of an unquoted $0", "dir=$(dirname -- $0)\n", "1:(top level)"},
		{"dirname of ${0}", "dir=\"$(dirname \"${0}\")\"\n", "1:(top level)"},
		{"backquotes", "dir=`dirname $0`\n", "1:(top level)"},
		{"cd to the directory of $0", "cd \"$(dirname \"$0\")\" || exit 1\n", "1:(top level)"},
		{"cd and pwd in a function", "root() {\n  cd \"$(dirname \"$0\")\" && pwd\n}\n", "2:root"},
		{"a default computed from $0", "DIR=\"${DIR:-$(cd \"$(dirname \"$0\")\" && pwd)}\"\n", "1:(top level)"},
		{"${0%/*}", "source \"${0%/*}/lib.sh\"\ncd ${0%/*}\n", "1:(top level) 2:(top level)"},
		{"realpath and readlink -f", "self=$(realpath \"$0\")\nself=$(readlink -f -- \"$0\")\n", "1:(top level) 2:(top level)"},
		{"one finding per $0", "dir=$(dirname \"$(readlink -f \"$0\")\")\n", "1:(top level)"},
		{"bash shebang", "#!/usr/bin/env bash\ncd \"$(dirname \"$0\")\"\n", "2:(top level)"},
		{"dirname of BASH_SOURCE", "source \"$(dirname \"${BASH_SOURCE[0]}\")/lib.sh\"\ncd \"${BASH_SOURCE%/*}\"\n", ""},
		{"$0 in messages", "echo \"usage: $0 <host>\" >&2\nprintf '%s: no host\\n' \"$0\" >&2\n", ""},
		{"the name of the program", "name=$(basename \"$0\")\nname=${0##*/}\necho \"${0##*/}: failed\"\n", ""},
		{"re-running the script", "exec \"$0\" \"$@\"\nbash \"$0\" --child\nexec sudo \"$0\" \"$@\"\n", ""},
		{"reading the script's own file", "tail -n +5 \"$0\"\n[[ -f \"$0\" ]] && source \"$0\"\n", ""},
		{"a file named after the program", "source \"$0.conf\"\nlock=\"${0%.sh}.lock\"\n", ""},
		{"source guard", "[[ $0 == \"${BASH_SOURCE[0]}\" ]] && main \"$@\"\nif [[ \"${BASH_SOURCE[0]}\" != \"$0\" ]]; then return; fi\n", ""},
		{"a heredoc", "cat >t.sh <<'EOF'\nsource \"$(dirname \"$0\")/lib.sh\"\nEOF\ncat >u.sh <<EOF\ncd \"$(dirname \"$0\")\"\nEOF\n", ""},
		{"a single-quoted string", "trap 'cd \"$(dirname \"$0\")\"' EXIT\n", ""},
		{"bash -c with $0 as its argument", "bash -c 'cd \"$(dirname \"$0\")\"' \"$0\"\n", ""},
		{"fallback of BASH_SOURCE", "dir=$(dirname \"${BASH_SOURCE[0]:-$0}\")\ndir=$(dirname \"${BASH_SOURCE:-$0}\")\n", ""},
		{"fallback under a test of the shell", "if [ -n \"${BASH_SOURCE:-}\" ]; then\n  d=$(dirname \"${BASH_SOURCE[0]}\")\nelse\n  d=$(dirname \"$0\")\nfi\n[ -n \"$ZSH_VERSION\" ] && d=$(dirname \"$0\")\n", ""},
		{"run directly only", "[[ ${BASH_SOURCE[0]} == \"$0\" ]] && cd \"$(dirname \"$0\")\"\n", ""},
		{"the guard ends with its if", "if [[ -n ${BASH_SOURCE:-} ]]; then :; fi\ncd \"$(dirname \"$0\")\"\n", "2:(top level)"},
		{"after a heredoc", "cat <<EOF\n$(dirname \"$0\")\nEOF\ncd \"$(dirname \"$0\")\"\n", "4:(top level)"},
		{"a sh script has no BASH_SOURCE", "#!/bin/sh\ncd \"$(dirname \"$0\")\"\n", ""},
		{"another variable", "dir=$(dirname \"$file\")\ndir=$(dirname \"$1\")\n", ""},
	})
	fs, _ := checktest.Findings(t, "dollar-zero-path", "f() {\n  . \"$(dirname \"$0\")/lib.sh\"\n}\n", "")
	if f := fs[0]; f.Col != 17 || f.Severity != "warning" ||
		f.Message != `dirname "$0" gives the directory of the script bash runs, not of this file: it is wrong when this file is sourced, by a test or another script; use dirname "${BASH_SOURCE[0]}"` {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "dollar-zero-path", "cd \"${0%/*}\"\n", "")
	if f := fs[0]; f.Col != 5 ||
		f.Message != `${0%/*} gives the directory of the script bash runs, not of this file: it is wrong when this file is sourced, by a test or another script; use ${BASH_SOURCE[0]%/*}` {
		t.Errorf("finding = %+v", f)
	}
}
