package retrywithoutbackoff

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestRetryWithoutBackoff(t *testing.T) {
	checktest.Cases(t, "retry-without-backoff", "", []checktest.Case{
		{"until a command, constant sleep", "until curl -fsS https://x; do\n  sleep 2\ndone\n", "2:(top level)"},
		{"for with break", "f() {\n  for i in 1 2 3; do\n    scp a h:b && break\n    sleep 5s\n  done\n}\n", "4:f"},
		{"backoff from the counter", "for i in 1 2 3; do\n  scp a h:b && break\n  sleep $((i * 2))\ndone\n", ""},
		{"backoff from a variable", "until ping -c1 h; do\n  sleep \"$delay\"\n  delay=$((delay * 2))\ndone\n", ""},
		{"pacing loop, not a retry", "i=0\nwhile [[ $i -lt 5 ]]; do\n  work\n  sleep 1\n  i=$((i + 1))\ndone\n", ""},
		{"until a test, no break", "until [[ -f /tmp/ready ]]; do sleep 1; done\n", ""},
		{"while true with break", "while true; do\n  check && break\n  sleep 0.5\ndone\n", "3:(top level)"},
		{"sleep in an inner loop belongs to it", "for h in a b; do\n  for i in 1 2; do :; done\n  sleep 3\ndone\n", ""},
	})
	fs, _ := checktest.Findings(t, "retry-without-backoff", "until curl -fsS https://x; do sleep 2; done\n", "")
	if f := fs[0]; f.Severity != "note" || f.Message != "retry waits a constant 2 between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt))" {
		t.Errorf("finding = %+v", f)
	}
}
