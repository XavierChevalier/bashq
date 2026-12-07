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

```bash
#!/usr/bin/env bash
# Sends the release notes to the API.
set -euo pipefail

api="$1"
curl -fsS -H "Authorization: Bearer ${API_TOKEN}" --data @notes.txt "${api}/releases"
```

bashq reports the header. While curl runs, its arguments hold the token,
expanded from the variable: `ps` shows
`curl -fsS -H Authorization: Bearer tok-5f2a9c41d …`. The arguments of a
process (`/proc/<pid>/cmdline`, mode `-r--r--r--`) can be read by every
user; its environment (`/proc/<pid>/environ`, `-r--------`) by its owner
only.

```text
notify.sh:6:11 error curl -H with a credential puts a secret on the command line, where any user can read it with ps: read the header from a file (-H @file) [secret-on-command-line]
```

## How to fix it

Give the secret through the environment, a file readable by the user
only, or standard input, as each tool allows (the last column of the table
below). For curl, a header can be read from a file: `-H @file`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Sends the release notes to the API.
set -euo pipefail

api="$1"
header="$(mktemp)"
trap 'rm -f "${header}"' EXIT
printf 'Authorization: Bearer %s\n' "${API_TOKEN}" >"${header}"
curl -fsS -H @"${header}" --data @notes.txt "${api}/releases"
```

The token is sent, and not shown: `ps` shows `curl -fsS -H @/tmp/…`, and
the server receives the `Authorization: Bearer` header.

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

```bash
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

`curl -u` hides the password in its own arguments once started, so `ps`
no longer shows it (blanked or starred, depending on the curl build); the
arguments it was started with, which `strace` (or auditd) records, hold it.
The other commands of the table (mysql, sshpass, docker login…) need a
server or a daemon to run; their arguments are read the same way.

## What is not reported

- `mysql -p` alone and `curl -u user` alone, which prompt for the
  password;
- `docker run -p 8080:80`, a port;
- literal secrets that [`hardcoded-secret`](../hardcoded-secret/README.md) reports
  already (`--password=hunter2`, a URL with a literal password): fixing
  that finding fixes this one.

```bash
# silent.sh
mysql -p app
curl -u deploy https://api.example.com
docker run -p 8080:80 app
```

```bash
# literal.sh: hardcoded-secret reports it
mysqldump --password=hunter2 app
```

```text
literal.sh:1:11 error --password is given a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
```

`curl -u` with the user alone asks for the password
(`Enter host password for user 'deploy':`).

## Resources

- [curl: `--user`](https://curl.se/docs/manpage.html#-u) and
  [`--header`](https://curl.se/docs/manpage.html#-H), which reads `@file`.
- [OWASP: Secrets Management cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)
