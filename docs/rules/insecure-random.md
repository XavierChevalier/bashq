[Documentation](../README.md) › [Rules](README.md) › `insecure-random`

# insecure-random

| Reports | Default |
| --- | --- |
| $RANDOM makes a password, token or file name | on |

`$RANDOM` makes something that must be unguessable. It has 32768 values
and comes from a generator seeded with the process ID and the time: an
attacker tries them all in a second.

```text
provision.sh:6:1 warning $RANDOM makes db_password: 32768 values, guessable; read /dev/urandom (openssl rand -hex 32) [insecure-random]
```

Reported:

- an assignment of a value using `$RANDOM` (or `RANDOM` in `$(( … ))`) to
  a variable named like a secret: password, passphrase, secret, token,
  key, salt, nonce, OTP, PIN, session ID, cookie;
- a path in `/tmp`, `/var/tmp` or `/dev/shm` named with `$RANDOM`
  (`/tmp/build.$RANDOM`): another user guesses it and creates it first;
- `$RANDOM` hashed into something that looks random
  (`echo $RANDOM | md5sum`): still 32768 values.

Not reported: `$RANDOM` for jitter or a port (`sleep $((RANDOM % 5))`),
and `$SRANDOM` (bash 5.1), which reads the system's cryptographic
generator.

**Fix it.** `openssl rand -hex 32`, `head -c 32 /dev/urandom | base64`,
`$SRANDOM` in bash 5.1 and later; `mktemp` for temporary files.
