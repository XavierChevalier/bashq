package missingdoubledash

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestMissingDoubleDash(t *testing.T) {
	checktest.Cases(t, "missing-double-dash", "", []checktest.Case{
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
		{"the value of an option is no operand", "touch -d \"$date\" -- \"$f\"\ntouch -r \"$ref\" -- \"$f\"\nmkdir -pm \"$mode\" -- \"$d\"\ncp -t \"$dir\" -- \"$f\"\ntouch --date \"$date\" -- \"$f\"\ngrep -rA \"$n\" -- \"$p\" f\n", ""},
		{"the operand after it is", "touch -d \"$date\" \"$f\"\nmkdir -m700 \"$d\"\ntouch --date=now \"$f\"\nrm -rf \"$d\"\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level)"},
		{"a wrapper passes its options on purpose", "exec grep -E \"$@\"\nrm -f $*\n", ""},
	})
}

func TestMessage(t *testing.T) {
	cases := []struct{ script, want string }{
		{"grep \"$p\" f\n", "grep takes the pattern from an expansion: a value starting with - is read as an option; put -- before it"},
	}
	for _, tc := range cases {
		fs, _ := checktest.Findings(t, "missing-double-dash", tc.script, "")
		if len(fs) != 1 || fs[0].Message != tc.want {
			t.Errorf("findings = %+v, want one with %q", fs, tc.want)
		}
	}
}
