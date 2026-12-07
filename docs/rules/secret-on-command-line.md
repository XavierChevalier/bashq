[Documentation](../README.md) › [Rules](README.md) › `secret-on-command-line`

# secret-on-command-line

| Reports | Default |
| --- | --- |
| a secret passed as an argument, visible in ps | on, error |

A password or a token is in the arguments of a command. Every user of the
machine can read the arguments of every process (`ps`, `/proc/*/cmdline`),
and CI systems, audit logs and shell histories record them. It does not
matter whether the secret is written in the script or comes from a
variable: once expanded, it is on the command line. Some tools, `curl -u`
for one, blank a password in their own arguments once started: it is
there until then, and anything that records the commands run (auditd,
`strace`) still sees it. The severity is `error`.

```text
backup.sh:7:13 error mysqldump --password puts a secret on the command line, where any user can read it with ps: set MYSQL_PWD or use --defaults-extra-file [secret-on-command-line]
```

Reported:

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

Not reported: `mysql -p` alone and `curl -u user` alone, which prompt;
`docker run -p 8080:80`, a port; and literal secrets that
[`hardcoded-secret`](hardcoded-secret.md) reports already (`--password=hunter2`,
a URL with a literal password): fixing that finding fixes this one.

**Fix it.** Give the secret through the environment, a file readable by
the user only, or standard input, as each tool allows (the last column).
