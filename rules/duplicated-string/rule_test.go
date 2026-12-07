package duplicatedstring

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestDuplicatedString(t *testing.T) {
	checktest.Cases(t, "duplicated-string", "", []checktest.Case{
		{"three times", "cp a /srv/app/current\nls /srv/app/current\nrm /srv/app/current\n", "3:(top level)"},
		{"command names are not strings", "journalctl_tail a\njournalctl_tail b\njournalctl_tail c\n", ""},
		{"twice is the max", "cp a /srv/app/current\nls /srv/app/current\n", ""},
		{"every occurrence after the max", "f() {\n  x=/srv/app/current\n  ls \"/srv/app/current\"\n  rm '/srv/app/current'\n  cd /srv/app/current\n}\n", "4:f 5:f"},
		{"short strings", "git checkout main\ngit checkout main\ngit checkout main\n", ""},
		{"options", "git log --no-pager\ngit log --no-pager\ngit log --no-pager\n", ""},
		{"URLs are hardcoded-uri's", "curl https://example.com/a\ncurl https://example.com/a\ncurl https://example.com/a\n", ""},
		{"strings with expansions", "ls \"$HOME/projects\"\nls \"$HOME/projects\"\nls \"$HOME/projects\"\n", ""},
		{"heredoc bodies", "cat <<EOF\n/srv/app/current\n/srv/app/current\n/srv/app/current\nEOF\n", ""},
		{"redirection targets count", "echo a >> /var/log/app.log\necho b >> /var/log/app.log\necho c >> /var/log/app.log\n", "3:(top level)"},
	})
	fs, _ := checktest.Findings(t, "duplicated-string", "cp a /srv/app/current\nls /srv/app/current\nrm /srv/app/current\n", "")
	if f := fs[0]; f.Value != 3 || f.Max != 2 || f.Col != 4 || f.Message != "\"/srv/app/current\" is written 3 times (first on line 1): make it a constant (max 2)" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := checktest.Findings(t, "duplicated-string", "cp a /srv/app/current\nls /srv/app/current\nrm /srv/app/current\n", "rules:\n  duplicated-string: {max: 3}\n"); got != "" {
		t.Errorf("max 3: %q", got)
	}
}
