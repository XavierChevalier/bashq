package archiveextraction

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestArchiveExtraction(t *testing.T) {
	checktest.Cases(t, "archive-extraction", "", []checktest.Case{
		{"tar -P", "tar -xPf backup.tar\n", "1:(top level)"},
		{"long -P", "tar --extract --absolute-names --file=b.tar\n", "1:(top level)"},
		{"-P when creating", "tar -cPf b.tar /etc\n", ""},
		{"downloaded then extracted", "curl -fsSLo app.tgz \"$url\"\ntar -xzf app.tgz\n", "2:(top level)"},
		{"wget and unzip", "f() {\n  wget -O tool.zip \"$url\"\n  unzip -q tool.zip -d /opt/tool\n}\n", "3:f"},
		{"verified first", "curl -fsSLo app.tgz \"$url\"\necho \"$sum  app.tgz\" | sha256sum -c -\ntar -xzf app.tgz\n", ""},
		{"signature checked", "curl -fsSLo app.tgz \"$url\"\ngpg --verify app.tgz.asc app.tgz\ntar xzf app.tgz\n", ""},
		{"another file", "curl -fsSLo app.tgz \"$url\"\ntar -xzf other.tgz\n", ""},
		{"piped into tar", "curl -fsSL \"$url\" | tar -xz -C /opt\n", "1:(top level)"},
		{"local archive", "tar -xzf backup.tgz\nunzip a.zip\n", ""},
		{"name from the URL", "curl -fsSLO https://x.io/dl/app-1.2.tgz\ntar xzf app-1.2.tgz\nwget -q https://x.io/tool.zip\nunzip tool.zip\n", "2:(top level) 4:(top level)"},
		{"download to stdout", "wget -qO- https://x.io/a.tgz > a.tgz\ntar xzf a.tgz\n", ""},
	})
	fs, _ := checktest.Findings(t, "archive-extraction", "curl -o a.tgz \"$u\"\ntar xzf a.tgz\n", "")
	if f := fs[0]; f.Message != "a.tgz is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c)" {
		t.Errorf("message = %q", f.Message)
	}
}
