package curlwithoutfail

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestCurlWithoutFail(t *testing.T) {
	checktest.Cases(t, "curl-without-fail", "", []checktest.Case{
		{"piped", "curl -s https://api/x | jq .name\n", "1:(top level)"},
		{"captured, in a function", "f() {\n  body=$(curl -sS \"$url\")\n}\n", "2:f"},
		{"to a file", "curl -sSLo app.tgz \"$url\"\ncurl \"$url\" > page.html\ncurl --output x \"$url\"\n", "1:(top level) 2:(top level) 3:(top level)"},
		{"a glued value is not an option", "curl -s -ofile https://x\n", "1:(top level)"},
		{"with --fail", "curl -fsSL https://x | bash -n\ncurl --fail -o x https://y\nv=$(curl -sf https://z)\ncurl -sS --fail-with-body \"$u\" > f\n", ""},
		{"--fail-early alone exits 0 on a 404", "curl -sS --fail-early -o x \"$u\"\ncurl -f --fail-early -o y \"$u\"\n", "1:(top level)"},
		{"status checked by hand", "code=$(curl -s -o /dev/null -w '%{http_code}' \"$u\")\n", ""},
		{"to the terminal", "curl https://example.com\n", ""},
		{"through sudo", "sudo curl -s -o /usr/local/bin/x \"$u\"\n", "1:(top level)"},
		{"a bashx mock is not curl", "test_x() {\n  mock curl --stdout ok\n  out=\"$(curl -s https://a)\"\n}\n", ""},
		{"nor a function of the file", "curl() { echo stub; }\nv=$(curl -s https://a)\n", ""},
	})
}
