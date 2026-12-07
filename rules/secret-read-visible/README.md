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

<!--
screen.py runs a script on a terminal (a pseudo-terminal), types hunter2
and Enter once the prompt is shown, and prints the screen.

```bash run requires=python3
cat >screen.py <<'PY'
import os, pty, select, sys, time
pid, fd = pty.fork()
if pid == 0:
    os.execvp("bash", ["bash", sys.argv[1]])
screen, typed, deadline = b"", False, time.time() + 5
while time.time() < deadline:
    if select.select([fd], [], [], 0.1)[0]:
        try:
            data = os.read(fd, 1024)
        except OSError:
            break
        if not data:
            break
        screen += data
    if not typed and screen.endswith(b": "):
        time.sleep(0.2)
        os.write(fd, b"hunter2\n")
        typed = True
os.waitpid(pid, 0)
sys.stdout.write(screen.decode().replace("\r", ""))
PY
```
-->

```bash file=setup.sh
#!/usr/bin/env bash
# Writes the database configuration.
set -euo pipefail
if [[ -z "${DB_PASSWORD:-}" ]]; then
  read -rp 'Database password: ' DB_PASSWORD
fi
echo "connecting"
```

bashq reports the `read`, and the screen shows why: the user types
`hunter2`, and the screen shows it.

```console requires=python3
$ bashq check --rule secret-read-visible setup.sh
setup.sh:5:3 warning read shows DB_PASSWORD on the screen as it is typed: use read -s [secret-read-visible]

✗ 1 issue: secret-read-visible 1 (1 file, 0 functions)
$ python3 screen.py setup.sh
Database password: hunter2
connecting
```

## How to fix it

`read -rsp 'Password: ' password; echo`: `-s` hides the input, and the
`echo` ends the line the user did not see.

### Compliant solution

```bash file=setup.sh
#!/usr/bin/env bash
# Writes the database configuration.
set -euo pipefail
if [[ -z "${DB_PASSWORD:-}" ]]; then
  read -rsp 'Database password: ' DB_PASSWORD; echo
fi
echo "connecting"
```

```console requires=python3
$ bashq check --rule secret-read-visible setup.sh
✓ No issues (1 file, 0 functions)
$ python3 screen.py setup.sh
Database password:
connecting
```

Without the `echo`, the next output goes on the line of the prompt:

```console requires=python3
$ sed 's/; echo$//' setup.sh >no-echo.sh && python3 screen.py no-echo.sh
Database password: connecting
```

## What bashq reports

`read` without `-s` (alone or grouped: `-rs`, `-srp`) into a variable
named like a secret, or after a prompt that asks for one
(`-p 'Password: '`, also passphrase, token, secret, API key, PIN).

```bash file=prompts.sh
read -rp 'Password: ' answer
read -r -p 'API key: ' value
read -r api_token
```

```console
$ bashq check --rule secret-read-visible prompts.sh
prompts.sh:1:1 warning read shows the answer to "Password: " on the screen as it is typed: use read -s [secret-read-visible]
prompts.sh:2:1 warning read shows the answer to "API key: " on the screen as it is typed: use read -s [secret-read-visible]
prompts.sh:3:1 warning read shows api_token on the screen as it is typed: use read -s [secret-read-visible]

✗ 3 issues: secret-read-visible 3 (1 file, 0 functions)
```

## What is not reported

`read -s`, alone or grouped, and a `read` of a value that is not a secret:

```bash file=silent.sh
read -rsp 'Password: ' answer
read -srp 'PIN: ' pin
read -r name
```

```console
$ bashq check --rule secret-read-visible silent.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#index-read):
  `read -s`, "Silent mode. If input is coming from a terminal, characters
  are not echoed."
