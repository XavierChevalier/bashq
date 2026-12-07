[Documentation](../README.md) › [Rules](README.md) › `secret-echoed`

# secret-echoed

| Reports | Default |
| --- | --- |
| a secret is printed or logged | on |

`echo`, `printf` or `logger` prints a variable named like a secret
(`TOKEN`, `DB_PASSWORD`, `API_KEY`…, the names of
[`hardcoded-secret`](hardcoded-secret.md)), its length included. The value
ends up on a screen, in a terminal scrollback, in CI logs that many people
read and that are kept for months, in syslog.

```text
release.sh:21:3 warning echo prints GITHUB_TOKEN, which ends up on screens and in CI logs: print that it is set, not its value [secret-echoed]
```

Reported when the output goes to the terminal, to standard error
(`>&2`, `/dev/stderr`), or to a file ending in `.log`, and always for
`logger`.

Not reported:

- a pipe into a command: `echo "$TOKEN" | docker login --password-stdin`
  is how a secret should be passed;
- a redirection to another file: writing a secret into a configuration or
  a credentials file (`> "$HOME/.token"`, `>> .env`) is how it is stored;
- `printf -v var …`, and `$( echo … )`, whose output is captured;
- `${TOKEN:+set}` and `${TOKEN+set}`, which print their word, never the
  value.

**Fix it.** Say that the secret is set, not what it is:

```bash
if [[ -n "${GITHUB_TOKEN:-}" ]]; then echo "GITHUB_TOKEN is set"; else echo "GITHUB_TOKEN is missing"; fi
```

Not `${GITHUB_TOKEN:-missing}`: when the token is set, that is the token.
