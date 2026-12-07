[Documentation](../../docs/README.md) › [Rules](../README.md) › `hardcoded-secret`

# hardcoded-secret

| Reports | Default |
| --- | --- |
| a password, token or key written in the code | on, error |

## Why is this an issue?

A secret is written in the code. Anyone who can read the script, its
history or its CI logs has it, and changing it means changing the code.
The severity is `error`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD=hunter2
echo "connecting with a password of ${#DB_PASSWORD} characters"
```

The password is in the file for whoever reads it, and in the trace of a
run under `xtrace`, as CI logs keep it: `bash -x` prints
`+ DB_PASSWORD=hunter2`.

```text
db.sh:3:1 error DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
```

## How to fix it

Read the secret from the environment (`: "${DB_PASSWORD:?set
DB_PASSWORD}"`), a file outside the repository, or a secret store, and
revoke the one that was committed: it stays in the history.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
: "${DB_PASSWORD:?set DB_PASSWORD}"
echo "connecting with a password of ${#DB_PASSWORD} characters"
```

The file holds no password. Run without `DB_PASSWORD`, the script stops
with status 1 and the message `DB_PASSWORD: set DB_PASSWORD`; run with
`DB_PASSWORD=hunter2`, it connects with a password of 7 characters.

(`xtrace` prints the value of `: "${DB_PASSWORD:?…}"` too: that is
[`xtrace-with-secrets`](../xtrace-with-secrets/README.md)'s finding.)

Once committed, the password stays in the history after the fix: the
file no longer holds it, but `git log -p` still shows `+DB_PASSWORD=hunter2`.

## What bashq reports

One finding per line:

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

```bash
#!/usr/bin/env bash
DB_PASSWORD=hunter2
GPG_PASSPHRASE=hunter2
APP_SECRET=hunter2
GITHUB_TOKEN=hunter2
STRIPE_API_KEY=hunter2
AWS_ACCESS_KEY=hunter2
AWS_SECRET_KEY=hunter2
SSH_PRIVATE_KEY=hunter2
OAUTH_CLIENT_SECRET=hunter2
GCP_CREDENTIALS=hunter2
db_password=hunter2
f() { local api_token=hunter2; }
export NPM_TOKEN=hunter2
declare -r VAULT_TOKEN=hunter2
mysql --password=hunter2
gh auth login --token=hunter2
A_TOKEN=x B_TOKEN=y
```

bashq reports each of the 17 lines of this `names.sh` once, naming the
variable or the option; `A_TOKEN=x B_TOKEN=y` is reported as `A_TOKEN`:

```text
names.sh:2:1 error DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:16:7 error --password is given a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
```

A credential format is reported in a command, in a heredoc body and in a
comment, and the message names the format: `an AWS access key`,
`a GitHub token`, `a GitLab token`, `a Slack token`, `a Google API key`,
`a Stripe key`, `an Anthropic API key`, `a private key`,
`a password in a URL`. This page holds none, so that it is not reported
itself.

## What is not reported

A value with an expansion comes from elsewhere: `TOKEN="$(vault read …)"`,
`PASSWORD="${PASSWORD:?}"`, `--password="$pw"`. Nor are empty values, names
that only start like a secret (`TOKEN_FILE`, `PASSWORD_URL`), or `passwd`,
which is `/etc/passwd` far more often than a password.

```bash
#!/usr/bin/env bash
TOKEN="$(vault read -field=token secret/ci)"
PASSWORD="${PASSWORD:?}"
mysql --password="$pw"
API_TOKEN=""
TOKEN_FILE=/run/secrets/token
PASSWORD_URL=https://vault.example.com
passwd=/etc/passwd
```

bashq reports none of them.

## Resources

- [OWASP Secrets Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)
- [CWE-798: Use of Hard-coded Credentials](https://cwe.mitre.org/data/definitions/798.html)
