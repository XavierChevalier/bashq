[Documentation](../README.md) › [Rules](README.md) › `hardcoded-secret`

# hardcoded-secret

| Reports | Default |
| --- | --- |
| a password, token or key written in the code | on, error |

A secret is written in the code. Anyone who can read the script, its
history or its CI logs has it, and changing it means changing the code.
The severity is `error`.

```text
db.sh:4 error DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
```

Reported, one finding per line:

- an assignment of a literal to a variable whose name ends in `PASSWORD`,
  `PASSPHRASE`, `SECRET`, `TOKEN`, `API_KEY`, `ACCESS_KEY`, `SECRET_KEY`,
  `PRIVATE_KEY`, `CLIENT_SECRET` or `CREDENTIALS`, in any case, through
  `local`, `export` and `declare` too;
- a literal given to an option of that name: `--password=hunter2`,
  `--token=…`;
- anywhere, heredoc bodies and comments included, a value with the format
  of a known credential: AWS access keys, GitHub, GitLab and Slack tokens,
  Google API, Stripe and Anthropic keys, private keys
  (`-----BEGIN … PRIVATE KEY-----`), and passwords in URLs
  (`https://user:password@host`).

A value with an expansion comes from elsewhere and is not reported:
`TOKEN="$(vault read …)"`, `PASSWORD="${PASSWORD:?}"`, `--password="$pw"`.
Nor are empty values, names that only start like a secret (`TOKEN_FILE`,
`PASSWORD_URL`), or `passwd`, which is `/etc/passwd` far more often than a
password.

**Fix it.** Read the secret from the environment (`: "${DB_PASSWORD:?set
DB_PASSWORD}"`), a file outside the repository, or a secret store, and
revoke the one that was committed: it stays in the history.
