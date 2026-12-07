[Documentation](../../docs/README.md) › [Rules](../README.md) › `insecure-random`

# insecure-random

| Reports | Default |
| --- | --- |
| $RANDOM makes a password, token or file name | on |

## Why is this an issue?

`$RANDOM` makes something that must be unguessable. It has 32768 values
and comes from a generator that a seed replays: an attacker lists them all
in well under a second, and finds the password among them.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Creates the database user.
set -euo pipefail

user="app"
db_password="app-${RANDOM}"
echo "${user}:${db_password}" >credentials
```

bashq reports the password. `$RANDOM` is never below 0 nor above 32767,
so the script can make 32768 passwords, `app-0` to `app-32767`: listing
them all takes a fraction of a second, and the list holds the one it
made. A seed replays the whole sequence: two shells that set `RANDOM=42`
print the same values.

```text
provision.sh:6:1 warning $RANDOM makes db_password: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32) [insecure-random]
```

## How to fix it

Read the system's cryptographic generator: `openssl rand -hex 32`,
`head -c 32 /dev/urandom | base64`, or `$SRANDOM` in bash 5.1 and later.
For a temporary file, `mktemp`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Creates the database user.
set -euo pipefail

user="app"
db_password="$(openssl rand -hex 32)"
echo "${user}:${db_password}" >credentials
```

The password is 64 hex digits from the system's generator;
`head -c 32 /dev/urandom | base64` makes 44 characters of the same
quality. `$SRANDOM` goes past 32767, a seed does not replay it, and it
reads the kernel's generator: a shell that expands it calls `getrandom`
more often than one that does not.

## What bashq reports

- an assignment of a value using `$RANDOM` (or `RANDOM` in `$(( … ))`) to
  a variable named like a secret: password, passphrase, secret, token,
  key, salt, nonce, OTP, PIN, session ID, cookie;
- a path in `/tmp`, `/var/tmp` or `/dev/shm` named with `$RANDOM`
  (`/tmp/build.$RANDOM`): another user guesses it and creates it first;
- `$RANDOM` hashed into something that looks random
  (`echo $RANDOM | md5sum`): still 32768 values.

```bash
api_token="$(( RANDOM * RANDOM ))"
session_id=$RANDOM
echo data >"/tmp/build.$RANDOM"
work="/var/tmp/job-${RANDOM}"
token="$(echo $RANDOM | md5sum | cut -c1-32)"
```

The hashed token is reported twice: once as a secret made with
`$RANDOM`, once for the hash.

A name in `/tmp` made with `$RANDOM` is one of 32768: another user creates
them all first, as links to a file of theirs, and the script writes into
it (in a sticky `/tmp`, Linux's `fs.protected_symlinks` refuses to follow
another user's link, but the name is still taken first). `mktemp` makes a
new file that only its owner reads (`-rw-------`), under a name with 10
random characters. A hash of `$RANDOM` is one of the 32768 hashes of its
values, which anyone can compute.

## What is not reported

- `$RANDOM` for jitter or a port (`sleep $((RANDOM % 5))`), where a guess
  harms nobody;
- `$SRANDOM` (bash 5.1), which reads the system's cryptographic generator,
  see above.

```bash
sleep $((RANDOM % 5))
port=$((20000 + RANDOM % 1000))
token="$SRANDOM$SRANDOM"
```

bash seeds `$RANDOM` from its process ID and the time; showing that would
need tools that choose both.

## Resources

- [Bash manual: Bash Variables](https://www.gnu.org/software/bash/manual/bash.html#Bash-Variables):
  `RANDOM` and `SRANDOM`.
- [OWASP: Cryptographic Storage cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cryptographic_Storage_Cheat_Sheet.html)
