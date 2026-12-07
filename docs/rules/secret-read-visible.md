[Documentation](../README.md) › [Rules](README.md) › `secret-read-visible`

# secret-read-visible

| Reports | Default |
| --- | --- |
| a password is read without read -s | on |

`read` reads a secret without `-s`: what the user types is shown on the
screen, to anyone looking at it or at a recording of the session.

```text
setup.sh:5:3 warning read shows DB_PASSWORD on the screen as it is typed: use read -s [secret-read-visible]
```

Reported: `read` without `-s` (alone or grouped: `-rs`, `-srp`) into a
variable named like a secret, or after a prompt that asks for one
(`-p 'Password: '`, also passphrase, token, secret, API key, PIN).

**Fix it.** `read -rsp 'Password: ' password; echo`: `-s` hides the
input, and the `echo` ends the line the user did not see.
