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

```bash
#!/usr/bin/env bash
# Publishes the release.
set -euo pipefail

echo "publishing with ${GITHUB_TOKEN}"
```

With `GITHUB_TOKEN` set, the script prints
`publishing with ghp_example7f3d0c2a`: the token itself.

```text
release.sh:5:1 warning echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
```

## How to fix it

Say that the secret is set, not what it is. Not
`${GITHUB_TOKEN:-missing}`: when the token is set, that is the token.

### Compliant solution

```bash
#!/usr/bin/env bash
# Publishes the release.
set -euo pipefail

if [[ -n "${GITHUB_TOKEN:-}" ]]; then echo "GITHUB_TOKEN is set"; else echo "GITHUB_TOKEN is missing"; fi
```

It prints `GITHUB_TOKEN is set`, or `GITHUB_TOKEN is missing` when the
token is empty or unset. `${GITHUB_TOKEN:-missing}` next to
`${GITHUB_TOKEN:+set}` would print `setghp_example7f3d0c2a`: the token.

## What bashq reports

The output goes to the terminal, to standard error (`>&2`,
`/dev/stderr`), or to a file ending in `.log`; and always for `logger`.

```bash
echo "token: ${GITHUB_TOKEN}"
echo "token length: ${#GITHUB_TOKEN}"
printf 'password=%s\n' "${DB_PASSWORD}" >&2
echo "${API_KEY}" >/dev/stderr
echo "${API_KEY}" >>deploy.log
logger "token ${GITHUB_TOKEN}"
```

The length tells how long the secret is (`token length: 19`); standard
error, `/dev/stderr` and a `.log` file get the value; `logger` sends it to
syslog.

## What is not reported

- a pipe into a command: `echo "$TOKEN" | docker login --password-stdin`
  is how a secret should be passed;
- a redirection to another file: writing a secret into a configuration or
  a credentials file (`> "$HOME/.token"`, `>> .env`) is how it is stored;
- `printf -v var …`, and `$( echo … )`, whose output is captured;
- `${TOKEN:+set}` and `${TOKEN+set}`, which print their word, never the
  value.

```bash
echo "${GITHUB_TOKEN}" | docker login ghcr.io -u bot --password-stdin
echo "${GITHUB_TOKEN}" >"${HOME}/.token"
echo "TOKEN=${GITHUB_TOKEN}" >>.env
printf -v header 'Authorization: Bearer %s' "${GITHUB_TOKEN}"
header="$(echo "Authorization: Bearer ${GITHUB_TOKEN}")"
echo "GITHUB_TOKEN: ${GITHUB_TOKEN:+set}"
```

None of them shows the token: the pipe gives it to the command, the files
and the variables hold it, and `${GITHUB_TOKEN:+set}` prints `set`.

## Resources

- [OWASP: Logging cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html):
  secrets are among the data not to log.
- [Bash manual: Shell Parameter Expansion](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameter-Expansion):
  `${parameter:+word}`.
