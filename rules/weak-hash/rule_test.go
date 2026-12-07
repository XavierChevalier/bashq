package weakhash

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestWeakHash(t *testing.T) {
	checktest.Cases(t, "weak-hash", "", []checktest.Case{
		{"md5sum -c checks a digest", "md5sum -c app.tar.gz.md5\n", "1:(top level)"},
		{"sha1sum of a download", "f() {\n  sha1sum app.tar.gz\n}\ncurl -fsSLO https://x/app.tar.gz\n", "2:f"},
		{"shasum defaults to sha1", "wget https://x/a\nshasum a\nshasum -a 1 a\n", "2:(top level) 3:(top level)"},
		{"shasum -a 256", "curl -O https://x/a\nshasum -a 256 a\nshasum -a512 a\nsha256sum -c sums\n", ""},
		{"openssl", "curl -O https://x/a\nopenssl md5 a\nopenssl dgst -sha1 a\nopenssl sha1 a\n", "2:(top level) 3:(top level) 4:(top level)"},
		{"openssl sha256", "curl -O https://x/a\nopenssl dgst -sha256 a\n", ""},
		{"local change detection", "sum=$(md5sum \"$conffile\" | cut -d' ' -f1)\nsha1sum \"$f\"\n", ""},
		{"in a string", "curl -O https://x/a\necho 'run md5sum'\n", ""},
	})
	fs, _ := checktest.Findings(t, "weak-hash", "sha1sum -c a.sha1\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "sha1 is broken: two files can have the same digest; use sha256sum, or check a signature" {
		t.Errorf("finding = %+v", f)
	}
}
