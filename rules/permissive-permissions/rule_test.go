package permissivepermissions

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestPermissivePermissions(t *testing.T) {
	checktest.Cases(t, "permissive-permissions", "", []checktest.Case{
		{"chmod 777", "chmod 777 /srv/app\n", "1:(top level)"},
		{"owner and group only", "chmod 755 a\nchmod 644 b\nchmod 775 c\nchmod 0600 d\n", ""},
		{"leading zero and recursive", "f() {\n  chmod -R 0777 /srv\n}\n", "2:f"},
		{"symbolic others", "chmod o+w a\nchmod a+w b\nchmod ugo+rwx c\nchmod o=rwx d\n", "1:(top level) 2:(top level) 3:(top level) 4:(top level)"},
		{"symbolic without others", "chmod u+w a\nchmod go-w b\nchmod g+w c\nchmod u=rwx,go=rx d\n", ""},
		{"symbolic list with others", "chmod u+x,o+w a\n", "1:(top level)"},
		{"no who follows the umask", "chmod +w a\nchmod +x b\n", ""},
		{"sticky shared directory", "chmod 1777 /srv/shared\n", ""},
		{"mode from a variable", "chmod \"$mode\" a\n", ""},
		{"umask that lets others write", "umask 000\numask 0\numask 0001\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"umask for the group", "umask 002\numask 022\numask 0077\n", ""},
		{"install and mkdir", "install -m 777 a /b\nmkdir -p -m 0777 /c\nmkdir --mode=666 /d\ninstall --mode 755 a /e\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"sudo chmod", "sudo chmod 666 /etc/app.conf\n", "1:(top level)"},
	})
	fs, _ := checktest.Findings(t, "permissive-permissions", "chmod -R 777 /srv\n", "")
	if f := fs[0]; f.Severity != "warning" || f.Message != "chmod 777 lets any user write: give write to the owner only (755, 644, u+w)" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = checktest.Findings(t, "permissive-permissions", "umask 000\n", "")
	if f := fs[0]; f.Message != "umask 000 lets any user write the files the script creates: use umask 022, or 077 for private files" {
		t.Errorf("umask message = %q", f.Message)
	}
}
