package secretoncommandline

import (
	"testing"

	"github.com/XavierChevalier/bashq/internal/check/checktest"
)

func TestSecretOnCommandLine(t *testing.T) {
	checktest.Cases(t, "secret-on-command-line", "", []checktest.Case{
		{"mysql -p glued", "mysql -u root -p\"$DB_PASS\" app\n", "1:(top level)"},
		{"mysql -p prompts", "mysql -u root -p app\nmysql -P 3306 app\n", ""},
		{"mysql --password=", "f() {\n  mysqldump --password=\"$pw\" app\n}\n", "2:f"},
		{"curl -u user:pass", "curl -u \"admin:$PASS\" https://x\ncurl --user \"$USER:$PASS\" https://x\n", "1:(top level) 2:(top level)"},
		{"curl -u user alone prompts", "curl -u admin https://x\n", ""},
		{"curl authorization header", "curl -H \"Authorization: Bearer $TOKEN\" https://x\ncurl --header \"X-Api-Key: $KEY\" https://x\n", "1:(top level) 2:(top level)"},
		{"curl other header", "curl -H \"Accept: $type\" https://x\n", ""},
		{"sshpass -p", "sshpass -p \"$pw\" ssh host\n", "1:(top level)"},
		{"sshpass -e reads the environment", "sshpass -e ssh host\n", ""},
		{"wget passwords", "wget --password=\"$pw\" https://x\nwget --http-password=\"$pw\" https://x\n", "1:(top level) 2:(top level)"},
		{"docker login -p", "docker login -u bot -p \"$TOKEN\" registry\necho \"$TOKEN\" | docker login -u bot --password-stdin registry\n", "1:(top level)"},
		{"docker run -p is a port", "docker run -p 8080:80 nginx\n", ""},
		{"htpasswd -b", "htpasswd -b -c .htpasswd admin \"$pw\"\n", "1:(top level)"},
		{"openssl pass:", "openssl enc -aes-256-cbc -pbkdf2 -pass \"pass:$KEY\" -in a\nopenssl enc -aes-256-cbc -pbkdf2 -pass env:KEY -in a\n", "1:(top level)"},
		{"password in a URL", "psql \"postgresql://app:$DB_PASSWORD@db/app\"\ngit clone \"https://bot:${TOKEN}@github.com/o/r.git\"\n", "1:(top level) 2:(top level)"},
		{"literal secrets are hardcoded-secret's", "mysql --password=hunter2 app\ngit clone https://bob:s3cret@git.example.com/r.git\n", ""},
	})
	fs, _ := checktest.Findings(t, "secret-on-command-line", "sshpass -p \"$pw\" ssh host\n", "")
	if f := fs[0]; f.Col != 9 || f.Severity != "error" || f.Message != "sshpass -p puts a secret on the command line, where any user can read it with ps: use sshpass -e (SSHPASS) or -f file" {
		t.Errorf("finding = %+v", f)
	}
}
