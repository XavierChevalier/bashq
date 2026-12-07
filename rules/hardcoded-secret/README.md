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

```bash file=db.sh
#!/usr/bin/env bash
set -euo pipefail
DB_PASSWORD=hunter2
echo "connecting with a password of ${#DB_PASSWORD} characters"
```

The password is in the file for whoever reads it, and in the trace of a
run under `xtrace`, as CI logs keep it:

```console
$ bashq check --rule hardcoded-secret db.sh
db.sh:3:1 error DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]

✗ 1 issue: hardcoded-secret 1 (1 file, 0 functions)
$ grep hunter2 db.sh
DB_PASSWORD=hunter2
$ bash -x db.sh 2>&1 | grep hunter2
+ DB_PASSWORD=hunter2
```

## How to fix it

Read the secret from the environment (`: "${DB_PASSWORD:?set
DB_PASSWORD}"`), a file outside the repository, or a secret store, and
revoke the one that was committed: it stays in the history.

### Compliant solution

```bash file=fixed.sh
#!/usr/bin/env bash
set -euo pipefail
: "${DB_PASSWORD:?set DB_PASSWORD}"
echo "connecting with a password of ${#DB_PASSWORD} characters"
```

The file holds no password; the script stops when none is given:

```console
$ bashq check --rule hardcoded-secret fixed.sh
✓ No issues (1 file, 0 functions)
$ grep -c hunter2 fixed.sh
0
$ env -u DB_PASSWORD bash fixed.sh; echo "exit status: $?"
fixed.sh: line 3: DB_PASSWORD: set DB_PASSWORD
exit status: 1
$ DB_PASSWORD=hunter2 bash fixed.sh
connecting with a password of 7 characters
```

(`xtrace` prints the value of `: "${DB_PASSWORD:?…}"` too: that is
[`xtrace-with-secrets`](../xtrace-with-secrets/README.md)'s finding.)

Once committed, the password stays in the history after the fix:

```console requires=git
$ export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=$PWD/gitconfig
$ git init -q repo && cp db.sh repo/ && cd repo
$ git add db.sh && git -c user.name=me -c user.email=me@example.com commit -qm "connect to the database"
$ cp ../fixed.sh db.sh && git -c user.name=me -c user.email=me@example.com commit -qam "read the password from the environment"
$ grep -c hunter2 db.sh
0
$ git log -p | grep '^+DB_PASSWORD'
+DB_PASSWORD=hunter2
$ cd ..
```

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

```bash file=names.sh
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

```console
$ bashq check --rule hardcoded-secret names.sh
names.sh:2:1 error DB_PASSWORD holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:3:1 error GPG_PASSPHRASE holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:4:1 error APP_SECRET holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:5:1 error GITHUB_TOKEN holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:6:1 error STRIPE_API_KEY holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:7:1 error AWS_ACCESS_KEY holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:8:1 error AWS_SECRET_KEY holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:9:1 error SSH_PRIVATE_KEY holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:10:1 error OAUTH_CLIENT_SECRET holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:11:1 error GCP_CREDENTIALS holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:12:1 error db_password holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:13:13 error api_token holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:14:8 error NPM_TOKEN holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:15:12 error VAULT_TOKEN holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:16:7 error --password is given a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:17:15 error --token is given a secret written in the code: read it from the environment or a secret store [hardcoded-secret]
names.sh:18:1 error A_TOKEN holds a secret written in the code: read it from the environment or a secret store [hardcoded-secret]

✗ 17 issues: hardcoded-secret 17 (1 file, 1 function)
```

The credential formats are built here at run time, so that this page holds
none: in a command, then in a heredoc body and a comment.

```console
$ r() { local i; for ((i = 0; i < $2; i++)); do printf %s "$1"; done; }
$ values=("AKIA$(r A 16)" "ghp_$(r a 36)" "glpat-$(r a 20)" "xoxb-$(r 1 12)" "AIza$(r a 35)"
>   "sk_live_$(r a 24)" "sk-ant-$(r a 24)" "-----BEGIN RSA $(r PRIVATE 1) KEY-----"
>   "https://deploy:hunter$(r 2 1)@example.com/repo.git")
$ { echo '#!/usr/bin/env bash'; printf 'curl -H "x: %s" "$url"\n' "${values[@]}"; } >formats.sh
$ bashq check --rule hardcoded-secret formats.sh
formats.sh:2:10 error an AWS access key is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:3:10 error a GitHub token is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:4:10 error a GitLab token is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:5:10 error a Slack token is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:6:10 error a Google API key is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:7:10 error a Stripe key is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:8:10 error an Anthropic API key is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:9:10 error a private key is written in the code: read it from the environment or a secret store [hardcoded-secret]
formats.sh:10:10 error a password in a URL is written in the code: read it from the environment or a secret store [hardcoded-secret]

✗ 9 issues: hardcoded-secret 9 (1 file, 0 functions)
$ { echo '#!/usr/bin/env bash'; for v in "${values[@]}"; do printf 'cat <<EOF\n%s\nEOF\n# %s\n' "$v" "$v"; done; } >text.sh
$ bashq check --rule hardcoded-secret text.sh
text.sh:3:1 error an AWS access key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:5:1 error an AWS access key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:7:1 error a GitHub token is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:9:1 error a GitHub token is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:11:1 error a GitLab token is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:13:1 error a GitLab token is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:15:1 error a Slack token is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:17:1 error a Slack token is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:19:1 error a Google API key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:21:1 error a Google API key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:23:1 error a Stripe key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:25:1 error a Stripe key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:27:1 error an Anthropic API key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:29:1 error an Anthropic API key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:31:1 error a private key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:33:1 error a private key is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:35:1 error a password in a URL is written in the code: read it from the environment or a secret store [hardcoded-secret]
text.sh:37:1 error a password in a URL is written in the code: read it from the environment or a secret store [hardcoded-secret]

✗ 18 issues: hardcoded-secret 18 (1 file, 0 functions)
```

## What is not reported

A value with an expansion comes from elsewhere: `TOKEN="$(vault read …)"`,
`PASSWORD="${PASSWORD:?}"`, `--password="$pw"`. Nor are empty values, names
that only start like a secret (`TOKEN_FILE`, `PASSWORD_URL`), or `passwd`,
which is `/etc/passwd` far more often than a password.

```bash file=quiet.sh
#!/usr/bin/env bash
TOKEN="$(vault read -field=token secret/ci)"
PASSWORD="${PASSWORD:?}"
mysql --password="$pw"
API_TOKEN=""
TOKEN_FILE=/run/secrets/token
PASSWORD_URL=https://vault.example.com
passwd=/etc/passwd
```

```console
$ bashq check --rule hardcoded-secret quiet.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [OWASP Secrets Management Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html)
- [CWE-798: Use of Hard-coded Credentials](https://cwe.mitre.org/data/definitions/798.html)
