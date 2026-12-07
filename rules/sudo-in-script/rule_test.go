package sudoinscript

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSudoInScript(t *testing.T) {
	checktest.Cases(t, "sudo-in-script", "", []checktest.Case{
		{"sudo a command", "sudo systemctl restart app\n", "1:(top level)"},
		{"in a function and a pipe", "f() {\n  echo x | sudo tee /etc/x >/dev/null\n}\n", "2:f"},
		{"re-run the script as root", "[[ $EUID -eq 0 ]] || exec sudo \"$0\" \"$@\"\nexec sudo -E \"${BASH_SOURCE[0]}\" \"$@\"\nexec sudo -u app \"$0\"\n", ""},
		{"credential checks", "sudo -v\nsudo -n true\nsudo -k\n", ""},
		{"remote sudo", "ssh \"$host\" sudo systemctl restart app\n", ""},
		{"word in a string", "echo 'run with sudo'\n", ""},
		{"full path", "/usr/bin/sudo reboot\n", "1:(top level)"},
	})
	fs, _ := checktest.Findings(t, "sudo-in-script", "sudo reboot\n", "")
	if f := fs[0]; f.Message != "sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo \"$0\" \"$@\" at the top), or say which privilege it needs" {
		t.Errorf("message = %q", f.Message)
	}
}
