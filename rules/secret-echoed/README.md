[Documentation](../../docs/README.md) › [Rules](../README.md) › `secret-echoed`

# secret-echoed

| Reports | Default |
| --- | --- |
| a secret is printed or logged | on |

## Why is this an issue?

`echo`, `printf` or `logger` prints a variable named like a secret
(`TOKEN`, `DB_PASSWORD`, `API_KEY`…, the names of
[`hardcoded-secret`](../hardcoded-secret/README.md)), its length included. The value
ends up on a screen, in a terminal scrollback, in CI logs that many people
read and that are kept for months, in syslog.

### Noncompliant code example

```bash file=release.sh
#!/usr/bin/env bash
# Publishes the release.
set -euo pipefail

echo "publishing with ${GITHUB_TOKEN}"
```

```console
$ export GITHUB_TOKEN="ghp_example7f3d0c2a"
$ bashq check --rule secret-echoed release.sh
release.sh:5:1 warning echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]

✗ 1 issue: secret-echoed 1 (1 file, 0 functions)
$ bash release.sh
publishing with ghp_example7f3d0c2a
```

## How to fix it

Say that the secret is set, not what it is. Not
`${GITHUB_TOKEN:-missing}`: when the token is set, that is the token.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
# Publishes the release.
set -euo pipefail

if [[ -n "${GITHUB_TOKEN:-}" ]]; then echo "GITHUB_TOKEN is set"; else echo "GITHUB_TOKEN is missing"; fi
```

```console
$ bashq check --rule secret-echoed release.sh
✓ No issues (1 file, 0 functions)
$ bash release.sh
GITHUB_TOKEN is set
$ GITHUB_TOKEN="" bash release.sh
GITHUB_TOKEN is missing
```

`${GITHUB_TOKEN:-missing}` next to `${GITHUB_TOKEN:+set}` prints the token:

```console
$ echo "GITHUB_TOKEN is ${GITHUB_TOKEN:+set}${GITHUB_TOKEN:-missing}"
GITHUB_TOKEN is setghp_example7f3d0c2a
```

## What bashq reports

The output goes to the terminal, to standard error (`>&2`,
`/dev/stderr`), or to a file ending in `.log`; and always for `logger`.

```bash file=forms.sh
echo "token: ${GITHUB_TOKEN}"
echo "token length: ${#GITHUB_TOKEN}"
printf 'password=%s\n' "${DB_PASSWORD}" >&2
echo "${API_KEY}" >/dev/stderr
echo "${API_KEY}" >>deploy.log
logger "token ${GITHUB_TOKEN}"
```

```console
$ bashq check --rule secret-echoed forms.sh
forms.sh:1:1 warning echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
forms.sh:2:1 warning echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
forms.sh:3:1 warning printf prints DB_PASSWORD, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
forms.sh:4:1 warning echo prints API_KEY, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
forms.sh:5:1 warning echo prints API_KEY, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
forms.sh:6:1 warning logger prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]

✗ 6 issues: secret-echoed 6 (1 file, 0 functions)
```

The length tells how long the secret is; standard error and a `.log` file
get the value:

```console
$ echo "token length: ${#GITHUB_TOKEN}"
token length: 19
$ bash -c 'echo "${GITHUB_TOKEN}" >&2' 2>stderr.txt; cat stderr.txt
ghp_example7f3d0c2a
$ bash -c 'printf "%s\n" "${GITHUB_TOKEN}" >/dev/stderr' 2>stderr.txt; cat stderr.txt
ghp_example7f3d0c2a
$ echo "${GITHUB_TOKEN}" >>deploy.log; cat deploy.log
ghp_example7f3d0c2a
```

`logger` sends it to syslog, here a socket of the page that stands for it:

<!--
```bash run requires=logger,python3
python3 -c '
import socket
s = socket.socket(socket.AF_UNIX, socket.SOCK_DGRAM)
s.bind("syslog.sock")
open("ready", "w").close()
s.settimeout(3)
open("syslog.txt", "wb").write(s.recv(4096))' >/dev/null 2>&1 &
SYSLOG_PID=$!
for _ in $(seq 50); do [[ -e ready ]] && break; sleep 0.1; done
```
-->

```console requires=logger,python3
$ logger -u syslog.sock "publishing with ${GITHUB_TOKEN}"; wait "${SYSLOG_PID}"
$ grep -o 'publishing with .*' syslog.txt
publishing with ghp_example7f3d0c2a
```

## What is not reported

- a pipe into a command: `echo "$TOKEN" | docker login --password-stdin`
  is how a secret should be passed;
- a redirection to another file: writing a secret into a configuration or
  a credentials file (`> "$HOME/.token"`, `>> .env`) is how it is stored;
- `printf -v var …`, and `$( echo … )`, whose output is captured;
- `${TOKEN:+set}` and `${TOKEN+set}`, which print their word, never the
  value.

```bash file=silent.sh
echo "${GITHUB_TOKEN}" | docker login ghcr.io -u bot --password-stdin
echo "${GITHUB_TOKEN}" >"${HOME}/.token"
echo "TOKEN=${GITHUB_TOKEN}" >>.env
printf -v header 'Authorization: Bearer %s' "${GITHUB_TOKEN}"
header="$(echo "Authorization: Bearer ${GITHUB_TOKEN}")"
echo "GITHUB_TOKEN: ${GITHUB_TOKEN:+set}"
```

None of them shows the token: the pipe gives it to the command (here a
stand-in `docker` that keeps what it reads), the files and the variables
hold it, and `${GITHUB_TOKEN:+set}` prints `set`.

<!--
```bash run
mkdir bin && printf '#!/bin/sh\ncat >"%s/docker.stdin"\n' "${PWD}" >bin/docker && chmod +x bin/docker
export PATH="${PWD}/bin:${PATH}"
```
-->

```console
$ bashq check --rule secret-echoed silent.sh
✓ No issues (1 file, 0 functions)
$ bash silent.sh
GITHUB_TOKEN: set
$ cat docker.stdin "${HOME}/.token" .env
ghp_example7f3d0c2a
ghp_example7f3d0c2a
TOKEN=ghp_example7f3d0c2a
```

## Resources

- [OWASP: Logging cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html):
  secrets are among the data not to log.
- [Bash manual: Shell Parameter Expansion](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameter-Expansion):
  `${parameter:+word}`.
