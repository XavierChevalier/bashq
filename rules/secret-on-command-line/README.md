[Documentation](../../docs/README.md) › [Rules](../README.md) › `secret-on-command-line`

# secret-on-command-line

| Reports | Default |
| --- | --- |
| a secret passed as an argument, visible in ps | on, error |

## Why is this an issue?

A password or a token is in the arguments of a command. Every user of the
machine can read the arguments of every process (`ps`, `/proc/*/cmdline`),
and CI systems, audit logs and shell histories record them. It does not
matter whether the secret is written in the script or comes from a
variable: once expanded, it is on the command line. Some tools, `curl -u`
for one, blank a password in their own arguments once started: it is
there until then, and anything that records the commands run (auditd,
`strace`) still sees it. The severity is `error`.

### Noncompliant code example

<!--
The API: a server on 127.0.0.1 that holds each request half a second, long
enough to read curl's arguments, and writes the requests to requests.log.
seen runs a command in the background and prints what ps shows of the curl
it starts, then the modes of that curl's cmdline and environ files.

```bash run requires=python3,curl,ps,pgrep
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1 TMPDIR="${PWD}"
cat >server.py <<'PY'
import os, socket, time
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen()
log = open("requests.log", "ab", buffering=0)
open("port.tmp", "w").write(str(s.getsockname()[1]))
os.rename("port.tmp", "port")
while True:
    c, _ = s.accept()
    c.settimeout(1)
    try:
        log.write(c.recv(65536))
        time.sleep(0.5)
        c.sendall(b"HTTP/1.1 201 Created\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
    except OSError:
        pass
    c.close()
PY
python3 server.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export API="http://127.0.0.1:$(<port)"
seen() {
  local pid=""
  "$@" >/dev/null 2>&1 &
  for _ in $(seq 100); do
    pid="$(pgrep -n -f "^curl .*${API}")" && break
    sleep 0.02
  done
  sleep 0.1
  ps -o args= -p "${pid}"
  stat -c '%A %n' "/proc/${pid}/cmdline" "/proc/${pid}/environ" | sed "s|/${pid}/|/<pid>/|"
  wait $!
}
echo "1.4: faster builds" >notes.txt
export API_TOKEN="tok-5f2a9c41d"
```
-->

```bash file=notify.sh
#!/usr/bin/env bash
# Sends the release notes to the API.
set -euo pipefail

api="$1"
curl -fsS -H "Authorization: Bearer ${API_TOKEN}" --data @notes.txt "${api}/releases"
```

bashq reports the header, and `ps` shows why: while curl runs, its
arguments hold the token, expanded from the variable. The arguments of a
process can be read by every user; its environment by its owner only.

```console requires=python3,curl,ps,pgrep
$ bashq check --rule secret-on-command-line notify.sh
notify.sh:6:11 error curl -H with a credential puts a secret on the command line, where any user can read it with ps: read the header from a file (-H @file) [secret-on-command-line]

✗ 1 issue: secret-on-command-line 1 (1 file, 0 functions)
$ seen bash notify.sh "${API}"
curl -fsS -H Authorization: Bearer tok-5f2a9c41d --data @notes.txt http://127.0.0.1:…/releases
-r--r--r-- /proc/<pid>/cmdline
-r-------- /proc/<pid>/environ
```

## How to fix it

Give the secret through the environment, a file readable by the user
only, or standard input, as each tool allows (the last column of the table
below). For curl, a header can be read from a file: `-H @file`.

### Compliant solution

```bash file=notify.sh
#!/usr/bin/env bash
# Sends the release notes to the API.
set -euo pipefail

api="$1"
header="$(mktemp)"
trap 'rm -f "${header}"' EXIT
printf 'Authorization: Bearer %s\n' "${API_TOKEN}" >"${header}"
curl -fsS -H @"${header}" --data @notes.txt "${api}/releases"
```

The token is sent, and not shown:

```console requires=python3,curl,ps,pgrep
$ bashq check --rule secret-on-command-line notify.sh
✓ No issues (1 file, 0 functions)
$ : >requests.log; seen bash notify.sh "${API}"
curl -fsS -H @… --data @notes.txt http://127.0.0.1:…/releases
-r--r--r-- /proc/<pid>/cmdline
-r-------- /proc/<pid>/environ
$ grep -c 'Authorization: Bearer tok-5f2a9c41d' requests.log
1
```

## What bashq reports

| Command | Form | Instead |
| --- | --- | --- |
| `mysql`, `mariadb`, `mysqldump`, `mysqladmin` | `-p"$pw"` (glued), `--password=…` | `MYSQL_PWD`, `--defaults-extra-file` |
| `curl` | `-u user:pass`, `--user …:…`, `-H "Authorization: …"` (also `X-Api-Key`, `Private-Token`, `Cookie`…) | `.netrc` (`--netrc-file`), `-K config`, `-H @file` |
| `sshpass` | `-p "$pw"` | `sshpass -e` (`SSHPASS`), `-f file` |
| `wget` | `--password=`, `--http-password=`, `--ftp-password=`, `--proxy-password=` | `.netrc`, `.wgetrc`, `--ask-password` |
| `docker`, `podman`, `helm`, `nerdctl` | `login -p …`, `login --password …` | `--password-stdin` |
| `htpasswd` | `-b` | `htpasswd -i` (standard input) |
| `openssl` | `-pass pass:…`, `-passin pass:…`, `-passout pass:…` | `pass env:VAR`, `pass file:path`, `pass stdin` |
| any command | a URL with a password, `"postgresql://app:$pw@db/app"`, `"https://bot:${TOKEN}@github.com/…"` | `.pgpass`, a git credential helper |

```bash file=forms.sh
mysqldump --password="${DB_PASSWORD}" app >backup.sql
mysql -p"${DB_PASSWORD}" app
curl -u "deploy:${PASSWORD}" https://api.example.com
sshpass -p "${PASSWORD}" ssh host
wget --http-password="${PASSWORD}" https://example.com/file
docker login -p "${TOKEN}" registry.example.com
htpasswd -b .htpasswd admin "${PASSWORD}"
openssl enc -aes-256-cbc -pbkdf2 -pass "pass:${PASSPHRASE}" -in a -out b
git clone "https://bot:${TOKEN}@github.com/acme/app.git"
psql "postgresql://app:${PGPASS}@db/app"
```

```console
$ bashq check --rule secret-on-command-line forms.sh
forms.sh:1:11 error mysqldump --password puts a secret on the command line, where any user can read it with ps: set MYSQL_PWD or use --defaults-extra-file [secret-on-command-line]
forms.sh:2:7 error mysql -p puts a secret on the command line, where any user can read it with ps: set MYSQL_PWD or use --defaults-extra-file [secret-on-command-line]
forms.sh:3:6 error curl -u user:password puts a secret on the command line, where any user can read it with ps: put it in a .netrc file (--netrc-file) or a config file (-K) [secret-on-command-line]
forms.sh:4:9 error sshpass -p puts a secret on the command line, where any user can read it with ps: use sshpass -e (SSHPASS) or -f file [secret-on-command-line]
forms.sh:5:6 error wget --http-password puts a secret on the command line, where any user can read it with ps: put it in a .netrc or .wgetrc file, or use --ask-password [secret-on-command-line]
forms.sh:6:14 error docker login -p puts a secret on the command line, where any user can read it with ps: pipe it to --password-stdin [secret-on-command-line]
forms.sh:7:10 error htpasswd -b puts a secret on the command line, where any user can read it with ps: use htpasswd -i, which reads it on standard input [secret-on-command-line]
forms.sh:8:40 error openssl pass: puts a secret on the command line, where any user can read it with ps: use -pass env:VAR or -pass file:path [secret-on-command-line]
forms.sh:9:11 error a URL with a password puts a secret on the command line, where any user can read it with ps: give the password through the tool's own variable or file (.netrc, .pgpass, a git credential helper) [secret-on-command-line]
forms.sh:10:6 error a URL with a password puts a secret on the command line, where any user can read it with ps: give the password through the tool's own variable or file (.netrc, .pgpass, a git credential helper) [secret-on-command-line]

✗ 10 issues: secret-on-command-line 10 (1 file, 0 functions)
```

`curl -u` hides the password in its own arguments once started, so `ps`
no longer shows it (blanked or starred, depending on the curl build); the
arguments it was started with, which `strace` (or auditd) records, hold it:

```console requires=python3,curl,ps,pgrep
$ seen curl -fsS -u "deploy:${API_TOKEN}" "${API}/releases" | awk -v t="${API_TOKEN}" '/releases/ { print (index($0, t) ? "token visible" : "token hidden") }'
token hidden
```

```console requires=curl,strace
$ strace -f -e trace=execve -s 256 curl -fsS -u "deploy:${API_TOKEN}" "${API}/releases" 2>&1 >/dev/null | grep -o '"-u", "[^"]*"'
"-u", "deploy:tok-5f2a9c41d"
```

The other commands of the table (mysql, sshpass, docker login…) are not
run here: they need a server or a daemon; their arguments are read the
same way.

## What is not reported

- `mysql -p` alone and `curl -u user` alone, which prompt for the
  password;
- `docker run -p 8080:80`, a port;
- literal secrets that [`hardcoded-secret`](../hardcoded-secret/README.md) reports
  already (`--password=hunter2`, a URL with a literal password): fixing
  that finding fixes this one.

```bash file=silent.sh
mysql -p app
curl -u deploy https://api.example.com
docker run -p 8080:80 app
```

```bash file=literal.sh
mysqldump --password=hunter2 app
```

```console
$ bashq check --rule secret-on-command-line silent.sh literal.sh
✓ No issues (2 files, 0 functions)
$ bashq check --rule hardcoded-secret literal.sh
literal.sh:1:11 error --password is given a secret written in the code: read it from the environment or a secret store [hardcoded-secret]

✗ 1 issue: hardcoded-secret 1 (1 file, 0 functions)
```

`curl -u` with the user alone asks for the password:

```console requires=curl
$ curl -fsS -u deploy "http://127.0.0.1:9/" 2>&1 | grep -o "Enter host password for user 'deploy':"
Enter host password for user 'deploy':
```

## Resources

- [curl: `--user`](https://curl.se/docs/manpage.html#-u) and
  [`--header`](https://curl.se/docs/manpage.html#-H), which reads `@file`.
- [OWASP: Secrets Management cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)
