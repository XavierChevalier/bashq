package remotedynamiccode

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestRemoteDynamicCode(t *testing.T) {
	checktest.Cases(t, "remote-dynamic-code", "", []checktest.Case{
		{"ssh with a variable", "ssh host \"rm -rf $dir\"\n", "1:(top level)"},
		{"options with values", "f() {\n  ssh -p 2222 -i key -o BatchMode=yes \"$host\" \"cd $dir\"\n}\n", "2:f"},
		{"a variable host, a static command", "ssh \"$host\" systemctl restart app\nssh -l \"$user\" \"$host\" 'uptime'\n", ""},
		{"no command", "ssh \"$host\"\n", ""},
		{"options in an array before the host", "readonly SSH_OPTS=(-o ConnectTimeout=10)\nssh \"${SSH_OPTS[@]}\" \"$host\" uptime\n", ""},
		{"options in an array, a dynamic command", "readonly SSH_OPTS=(-o ConnectTimeout=10)\nssh \"${SSH_OPTS[@]}\" \"$host\" \"rm $f\"\n", "2:(top level)"},
		{"values quoted with printf %q", "ssh \"$host\" \"bash -s -- $(printf '%q ' \"$dir\" \"$v\")\" < remote.sh\n", ""},
		{"values quoted with @Q", "ssh \"$host\" \"rm -rf ${dir@Q}\"\n", ""},
		{"printf without %q is no quoting", "ssh \"$host\" \"rm $(printf '%s' \"$dir\")\"\n", "1:(top level)"},
		{"one value quoted, another not", "ssh \"$host\" \"cp ${a@Q} $b\"\n", "1:(top level)"},
		{"option value looks like a host", "ssh -o \"$opt\" host uptime\n", ""},
		{"su -c", "su - app -c \"deploy $version\"\n", "1:(top level)"},
		{"su -c static", "su app -c 'deploy --all'\n", ""},
		{"su --command=", "su app --command=\"deploy $v\"\n", "1:(top level)"},
		{"docker exec", "docker exec web sh -c \"rm $f\"\nkubectl exec web -- bash -c \"$cmd\"\n", "1:(top level) 2:(top level)"},
		{"xargs sh -c", "xargs -I{} sh -c \"cp {} $dest\"\n", "1:(top level)"},
		{"find -exec sh -c with {}", "find . -name '*.log' -exec sh -c 'gzip {}' \\;\n", "1:(top level)"},
		{"find -exec sh -c with arguments", "find . -exec sh -c 'gzip \"$1\"' _ {} \\;\n", ""},
		{"sudo sh -c is dynamic-code's", "sudo sh -c \"$cmd\"\n", ""},
	})
	fs, _ := checktest.Findings(t, "remote-dynamic-code", "su app -c \"run $x\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "su -c runs a string built at run time as another user, whose shell parses the values again: pass them as arguments (su -c 'cmd \"$1\"' user _ \"$value\")" {
		t.Errorf("finding = %+v", f)
	}
}
