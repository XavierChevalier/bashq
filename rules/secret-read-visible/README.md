[Documentation](../../docs/README.md) › [Rules](../README.md) › `secret-read-visible`

# secret-read-visible

| Reports | Default |
| --- | --- |
| a password is read without read -s | on |

## Why is this an issue?

`read` reads a secret without `-s`: on a terminal, what the user types is
shown on the screen as it is typed, to anyone looking at it or at a
recording of the session.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Writes the database configuration.
set -euo pipefail
if [[ -z "${DB_PASSWORD:-}" ]]; then
  read -rp 'Database password: ' DB_PASSWORD
fi
echo "connecting"
```

bashq reports the `read`. On a terminal, when the user types `hunter2`,
the screen shows `Database password: hunter2`.

```text
setup.sh:5:3 warning read shows DB_PASSWORD on the screen as it is typed: use read -s [secret-read-visible]
```

## How to fix it

`read -rsp 'Password: ' password; echo`: `-s` hides the input, and the
`echo` ends the line the user did not see.

### Compliant solution

```bash
#!/usr/bin/env bash
# Writes the database configuration.
set -euo pipefail
if [[ -z "${DB_PASSWORD:-}" ]]; then
  read -rsp 'Database password: ' DB_PASSWORD; echo
fi
echo "connecting"
```

The screen shows `Database password:`, then `connecting` on the next
line; the password does not appear. Without the `echo`, the next output
goes on the line of the prompt: `Database password: connecting`.

## What bashq reports

`read` without `-s` (alone or grouped: `-rs`, `-srp`) into a variable
named like a secret, or after a prompt that asks for one
(`-p 'Password: '`, also passphrase, token, secret, API key, PIN).

```bash
read -rp 'Password: ' answer
read -r -p 'API key: ' value
read -r api_token
```

The finding names the prompt, or the variable:

```text
prompts.sh:1:1 warning read shows the answer to "Password: " on the screen as it is typed: use read -s [secret-read-visible]
prompts.sh:3:1 warning read shows api_token on the screen as it is typed: use read -s [secret-read-visible]
```

## What is not reported

`read -s`, alone or grouped, and a `read` of a value that is not a secret:

```bash
read -rsp 'Password: ' answer
read -srp 'PIN: ' pin
read -r name
```

## Resources

- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#index-read):
  `read -s`, "Silent mode. If input is coming from a terminal, characters
  are not echoed."
