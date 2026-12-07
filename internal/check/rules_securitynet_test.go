package check

import "testing"

func TestTLSVerificationDisabled(t *testing.T) {
	runCases(t, "tls-verification-disabled", "", []ruleCase{
		{"curl -k", "curl -k https://x\n", "1:(top level)"},
		{"grouped short options", "f() {\n  curl -sSkL https://x\n}\n", "2:f"},
		{"long option", "curl --insecure https://x\n", "1:(top level)"},
		{"k in the value of an option", "curl -okey.txt https://x\ncurl -H k https://x\ncurl -o k https://x\n", ""},
		{"through sudo", "sudo curl -k https://x\n", "1:(top level)"},
		{"wget", "wget --no-check-certificate https://x\n", "1:(top level)"},
		{"git -c", "git -c http.sslVerify=false clone https://x\n", "1:(top level)"},
		{"git config", "git config --global http.sslverify false\n", "1:(top level)"},
		{"GIT_SSL_NO_VERIFY", "export GIT_SSL_NO_VERIFY=1\n", "1:(top level)"},
		{"prefix assignment", "GIT_SSL_NO_VERIFY=true git pull\n", "1:(top level)"},
		{"node", "NODE_TLS_REJECT_UNAUTHORIZED=0 npm ci\n", "1:(top level)"},
		{"python", "f() {\n  local PYTHONHTTPSVERIFY=0\n}\n", "2:f"},
		{"env", "env NODE_TLS_REJECT_UNAUTHORIZED=0 node app.js\n", "1:(top level)"},
		{"variables that keep checking", "NODE_TLS_REJECT_UNAUTHORIZED=1\nPYTHONHTTPSVERIFY=1\n", ""},
		{"git disables whatever the value", "GIT_SSL_NO_VERIFY=false\n", "1:(top level)"},
		{"pip trusted host", "pip install --trusted-host pypi.example.com -r req.txt\n", "1:(top level)"},
		{"npm strict-ssl", "npm config set strict-ssl false\nyarn config set strict-ssl false\n", "1:(top level) 2:(top level)"},
		{"kubectl", "kubectl --insecure-skip-tls-verify get pods\nhelm install x y --insecure-skip-tls-verify=true\n", "1:(top level) 2:(top level)"},
		{"kubectl keeps checking", "kubectl --insecure-skip-tls-verify=false get pods\nnpm config set strict-ssl true\n", ""},
		{"git config true", "git config http.sslVerify true\ngit -c http.sslVerify=true pull\n", ""},
	})
	fs, _ := findingsOf(t, "tls-verification-disabled", "wget --no-check-certificate https://x\n", "")
	if f := fs[0]; f.Col != 6 || f.Severity != "error" ||
		f.Message != "wget --no-check-certificate does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA" {
		t.Errorf("finding = %+v", f)
	}
	if _, got := findingsOf(t, "tls-verification-disabled", "echo 'curl -k'\n# curl -k\n", ""); got != "" {
		t.Errorf("text is not a command: %q", got)
	}
}

func TestHostKeyVerificationDisabled(t *testing.T) {
	runCases(t, "host-key-verification-disabled", "", []ruleCase{
		{"ssh -o", "ssh -o StrictHostKeyChecking=no host true\n", "1:(top level)"},
		{"glued", "f() {\n  scp -oStrictHostKeyChecking=no a host:\n}\n", "2:f"},
		{"space form", "ssh -o 'StrictHostKeyChecking no' host\n", "1:(top level)"},
		{"known hosts to /dev/null", "sftp -o UserKnownHostsFile=/dev/null host\n", "1:(top level)"},
		{"rsync -e", "rsync -a -e \"ssh -o StrictHostKeyChecking=no\" src host:dst\n", "1:(top level)"},
		{"GIT_SSH_COMMAND", "export GIT_SSH_COMMAND='ssh -o StrictHostKeyChecking=no'\n", "1:(top level)"},
		{"one per command", "ssh -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null host\n", "1:(top level)"},
		{"accept-new trusts once", "ssh -o StrictHostKeyChecking=accept-new host\nssh -o StrictHostKeyChecking=yes host\n", ""},
		{"text", "echo 'ssh -o StrictHostKeyChecking=no'\n", ""},
	})
	fs, _ := findingsOf(t, "host-key-verification-disabled", "ssh -o StrictHostKeyChecking=no host\n", "")
	if f := fs[0]; f.Col != 8 || f.Severity != "error" || f.Message != "StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked)" {
		t.Errorf("finding = %+v", f)
	}
}

func TestClearTextProtocol(t *testing.T) {
	runCases(t, "clear-text-protocol", "", []ruleCase{
		{"curl http", "curl -fsSL http://example.com/install.sh -o i.sh\n", "1:(top level)"},
		{"wget ftp", "f() {\n  wget \"ftp://mirror.example.com/$file\"\n}\n", "2:f"},
		{"git clone", "git clone http://git.example.com/r.git\ngit remote add origin http://git.example.com/r.git\n", "1:(top level) 2:(top level)"},
		{"pip index", "pip install --index-url http://pypi.example.com/simple x\npip install -i http://pypi.example.com/simple y\n", "1:(top level) 2:(top level)"},
		{"glued index", "pip install --extra-index-url=http://pypi.example.com/simple x\n", "1:(top level)"},
		{"npm registry", "npm install --registry http://npm.example.com\nnpm config set registry http://npm.example.com\n", "1:(top level) 2:(top level)"},
		{"clear-text tools", "telnet host 23\nftp host\n", "1:(top level) 2:(top level)"},
		{"https", "curl https://example.com\ngit clone https://x/r.git\nsftp host\n", ""},
		{"local addresses", "curl http://localhost:8080/health\ncurl http://127.0.0.1/x\ncurl \"http://[::1]:9000\"\ncurl http://web.localhost/\n", ""},
		{"text", "echo 'curl http://example.com'\n# wget http://x\ncat <<EOF\nhttp://x\nEOF\n", ""},
		{"a variable host", "curl \"http://${host}:8080/health\"\n", "1:(top level)"},
	})
	fs, _ := findingsOf(t, "clear-text-protocol", "curl http://example.com\n", "")
	if f := fs[0]; f.Col != 6 || f.Severity != "warning" || f.Message != "http:// sends and receives in clear text: anyone on the network can read or change it; use https" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = findingsOf(t, "clear-text-protocol", "telnet host\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "telnet sends and receives in clear text, passwords included: use ssh" {
		t.Errorf("finding = %+v", f)
	}
}

func TestRemoteDynamicCode(t *testing.T) {
	runCases(t, "remote-dynamic-code", "", []ruleCase{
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
	fs, _ := findingsOf(t, "remote-dynamic-code", "su app -c \"run $x\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "su -c runs a string built at run time as another user, whose shell parses the values again: pass them as arguments (su -c 'cmd \"$1\"' user _ \"$value\")" {
		t.Errorf("finding = %+v", f)
	}
}

func TestSecretOnCommandLine(t *testing.T) {
	runCases(t, "secret-on-command-line", "", []ruleCase{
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
	fs, _ := findingsOf(t, "secret-on-command-line", "sshpass -p \"$pw\" ssh host\n", "")
	if f := fs[0]; f.Col != 9 || f.Severity != "error" || f.Message != "sshpass -p puts a secret on the command line, where any user can read it with ps: use sshpass -e (SSHPASS) or -f file" {
		t.Errorf("finding = %+v", f)
	}
}

func TestSecretEchoed(t *testing.T) {
	runCases(t, "secret-echoed", "", []ruleCase{
		{"echo a token", "echo \"token: $GITHUB_TOKEN\"\n", "1:(top level)"},
		{"to stderr", "f() {\n  printf 'pw=%s\\n' \"${db_password}\" >&2\n}\n", "2:f"},
		{"to a log", "echo \"$API_KEY\" >> /var/log/deploy.log\n", "1:(top level)"},
		{"logger", "logger \"using $SECRET\"\n", "1:(top level)"},
		{"an alternate value never prints the secret", "echo \"token: ${GITHUB_TOKEN:+set}\"\necho \"${API_KEY+given}\"\n", ""},
		{"but its word can", "echo \"${GITHUB_TOKEN:+$GITHUB_TOKEN}\"\n", "1:(top level)"},
		{"piped to a command", "echo \"$TOKEN\" | docker login -u bot --password-stdin r\nprintf '%s' \"$PASSWORD\" | sudo -S true\n", ""},
		{"written to a file", "echo \"$TOKEN\" > \"$HOME/.token\"\nprintf '%s\\n' \"$PASSWORD\" >> .env\n", ""},
		{"printf -v", "printf -v auth 'Bearer %s' \"$TOKEN\"\n", ""},
		{"not a secret", "echo \"$TOKEN_FILE $user\"\n", ""},
		{"the length", "echo \"${#PASSWORD} characters\"\n", "1:(top level)"},
		{"captured by a substitution", "auth=$(echo -n \"bot:$TOKEN\")\n", ""},
	})
	fs, _ := findingsOf(t, "secret-echoed", "echo \"$GITHUB_TOKEN\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value" {
		t.Errorf("finding = %+v", f)
	}
}

func TestSecretReadVisible(t *testing.T) {
	runCases(t, "secret-read-visible", "", []ruleCase{
		{"read a password", "read -r DB_PASSWORD\n", "1:(top level)"},
		{"read -s", "read -rs DB_PASSWORD\nread -s -r token\n", ""},
		{"a prompt asking for a password", "f() {\n  read -rp 'Password: ' answer\n}\n", "2:f"},
		{"a prompt with -s", "read -srp 'Password: ' answer\n", ""},
		{"an ordinary prompt", "read -rp 'Host: ' host\nread -r line\n", ""},
		{"-s in the value of -p", "read -p '-s' token\n", "1:(top level)"},
	})
	fs, _ := findingsOf(t, "secret-read-visible", "read -r DB_PASSWORD\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "read shows DB_PASSWORD on the screen as it is typed: use read -s" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = findingsOf(t, "secret-read-visible", "read -rp 'Password: ' answer\n", "")
	if f := fs[0]; f.Message != "read shows the answer to \"Password: \" on the screen as it is typed: use read -s" {
		t.Errorf("finding = %+v", f)
	}
}

func TestXtraceWithSecrets(t *testing.T) {
	runCases(t, "xtrace-with-secrets", "", []ruleCase{
		{"set -x then a token", "set -x\ncurl -H \"Authorization: $TOKEN\" https://x\n", "1:(top level)"},
		{"set +x around the secret", "set -x\nmake\nset +x\nlogin \"$TOKEN\"\n", ""},
		{"turned on again", "set -x\nset +x\nlogin \"$TOKEN\"\nset -x\nuse \"$API_KEY\"\n", "4:(top level)"},
		{"long form", "set -o xtrace\nDB_PASSWORD=$(cat pw)\n", "1:(top level)"},
		{"grouped flags", "set -eux\nlogin \"$TOKEN\"\n", "1:(top level)"},
		{"in a function", "f() {\n  set -x\n  login \"$TOKEN\"\n}\n", "2:f"},
		{"shebang -x", "#!/bin/bash -x\nlogin \"$TOKEN\"\n", "1:"},
		{"no secret", "set -x\nmake \"$target\"\n", ""},
		{"one finding per set -x", "set -x\nlogin \"$TOKEN\"\nuse \"$SECRET\"\n", "1:(top level)"},
	})
	fs, _ := findingsOf(t, "xtrace-with-secrets", "set -x\nlogin \"$TOKEN\"\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "set -x prints the commands it runs, TOKEN included: turn it off (set +x) around the secrets" {
		t.Errorf("finding = %+v", f)
	}
}

func TestWeakHash(t *testing.T) {
	runCases(t, "weak-hash", "", []ruleCase{
		{"md5sum -c checks a digest", "md5sum -c app.tar.gz.md5\n", "1:(top level)"},
		{"sha1sum of a download", "f() {\n  sha1sum app.tar.gz\n}\ncurl -fsSLO https://x/app.tar.gz\n", "2:f"},
		{"shasum defaults to sha1", "wget https://x/a\nshasum a\nshasum -a 1 a\n", "2:(top level) 3:(top level)"},
		{"shasum -a 256", "curl -O https://x/a\nshasum -a 256 a\nshasum -a512 a\nsha256sum -c sums\n", ""},
		{"openssl", "curl -O https://x/a\nopenssl md5 a\nopenssl dgst -sha1 a\nopenssl sha1 a\n", "2:(top level) 3:(top level) 4:(top level)"},
		{"openssl sha256", "curl -O https://x/a\nopenssl dgst -sha256 a\n", ""},
		{"local change detection", "sum=$(md5sum \"$conffile\" | cut -d' ' -f1)\nsha1sum \"$f\"\n", ""},
		{"in a string", "curl -O https://x/a\necho 'run md5sum'\n", ""},
	})
	fs, _ := findingsOf(t, "weak-hash", "sha1sum -c a.sha1\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "sha1 is broken: two files can have the same digest; use sha256sum, or check a signature" {
		t.Errorf("finding = %+v", f)
	}
}

func TestWeakCipher(t *testing.T) {
	runCases(t, "weak-cipher", "", []ruleCase{
		{"des3", "openssl enc -des3 -pbkdf2 -in a -out a.enc\n", "1:(top level)"},
		{"subcommand form", "f() {\n  openssl rc4 -pbkdf2 -in a\n}\n", "2:f"},
		{"ecb", "openssl enc -aes-128-ecb -pbkdf2 -in a\n", "1:(top level)"},
		{"a key protected with des", "openssl genrsa -des3 -out key.pem 2048\n", "1:(top level)"},
		{"strong cipher", "openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -in a\nopenssl req -new -nodes -key k\nopenssl x509 -in c -noout -dates\n", ""},
		{"enc without pbkdf2", "openssl enc -aes-256-cbc -salt -in a -out a.enc\n", "1:(top level)"},
		{"enc -a encodes the ciphertext", "openssl enc -aes-256-cbc -a -in a\n", "1:(top level)"},
		{"enc with a raw key", "openssl enc -aes-256-cbc -K \"$key\" -iv \"$iv\" -in a\n", ""},
		{"decrypting base64 is no cipher", "openssl enc -base64 -d -in a\nopenssl base64 -d -in a\n", ""},
	})
	fs, _ := findingsOf(t, "weak-cipher", "openssl enc -des3 -pbkdf2 -in a\n", "")
	if f := fs[0]; f.Col != 13 || f.Severity != "error" || f.Message != "des3 is a broken cipher: use -aes-256-cbc -pbkdf2, or age or gpg" {
		t.Errorf("finding = %+v", f)
	}
	fs, _ = findingsOf(t, "weak-cipher", "openssl enc -aes-256-cbc -in a\n", "")
	if f := fs[0]; f.Col != 1 || f.Message != "openssl enc derives the key from the password with one round of hashing, quick to brute force: add -pbkdf2 -iter 600000" {
		t.Errorf("finding = %+v", f)
	}
}

func TestInsecureRandom(t *testing.T) {
	runCases(t, "insecure-random", "", []ruleCase{
		{"a password", "password=\"pw$RANDOM$RANDOM\"\n", "1:(top level)"},
		{"a local salt", "f() {\n  local salt=$((RANDOM % 1000))\n}\n", "2:f"},
		{"a temp file", "out=/tmp/build.$RANDOM\necho x > \"/tmp/x-${RANDOM}.log\"\n", "1:(top level) 2:(top level)"},
		{"hashed into a token", "echo \"$RANDOM\" | md5sum\n", "1:(top level)"},
		{"ordinary uses", "sleep $((RANDOM % 5))\nport=$((30000 + RANDOM % 1000))\nid=$RANDOM\n", ""},
		{"SRANDOM is cryptographic", "token=$SRANDOM$SRANDOM\n", ""},
	})
	fs, _ := findingsOf(t, "insecure-random", "token=$RANDOM\n", "")
	if f := fs[0]; f.Col != 1 || f.Severity != "warning" || f.Message != "$RANDOM makes token: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32)" {
		t.Errorf("finding = %+v", f)
	}
}

// securitynet tests end here.
