package errortostdout

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestErrorToStdout(t *testing.T) {
	checktest.Cases(t, "error-to-stdout", "", []checktest.Case{
		{"error text on stdout", "echo \"error: no config\"\n", "1:(top level)"},
		{"words of failure, printf, echo -e", "f() {\n  printf 'Cannot open %s\\n' \"$f\"\n  echo -e \"Failed to connect\"\n  echo \"deploy: error: bad host\"\n}\n", "2:f 3:f 4:f"},
		{"message before a failing exit", "[[ -f $c ]] || { echo \"no config at $c\"; exit 1; }\n", "1:(top level)"},
		{"message before return 2 in a branch", "f() {\n  if [[ -z $1 ]]; then\n    echo \"usage: f <name>\"\n    return 2\n  fi\n}\n", "3:f"},
		{"to stderr", "echo \"error: x\" >&2\necho \"error: y\" 1>&2\necho \"fatal\" >/dev/stderr\n", ""},
		{"a block or a function redirected to stderr", "{ echo \"error: x\"; exit 1; } >&2\ndie() {\n  echo \"fatal: $1\"\n  exit 1\n} >&2\n", ""},
		{"to a file or captured", "echo \"error: x\" >>log\nmsg=$(echo \"error: x\")\necho \"error\" | logger\n", ""},
		{"exit 0 is no failure", "echo \"done\"\nexit 0\n", ""},
		{"an error before return 0 is the function's result", "result() {\n  [[ -s $1 ]] || {\n    echo \"ERROR no answer, see $1\"\n    return 0\n  }\n  echo \"error: $1\"\n  return\n}\n", "6:result"},
		{"usage on --help goes to stdout", "echo \"usage: deploy.sh <host>\"\n", ""},
		{"error in the middle of a word is not an error", "echo \"terror\"\necho \"errors found: 0\"\n", ""},
	})
}
