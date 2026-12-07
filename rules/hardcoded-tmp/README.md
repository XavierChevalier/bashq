[Documentation](../../docs/README.md) › [Rules](../README.md) › `hardcoded-tmp`

# hardcoded-tmp

| Reports | Default |
| --- | --- |
| a fixed path in /tmp, which any user can create first | on |

## Why is this an issue?

A path inside `/tmp`, `/var/tmp` or `/dev/shm` is written in the code:
`/tmp/app.log`, `"/tmp/build-$$"`. Every user can write there: another one
can create the file first, as a link to one of your files that the script
then overwrites, or as a file of theirs that it then reads. (Linux's
`fs.protected_symlinks` and `fs.protected_regular`, on in most
distributions, refuse to follow such a link or to write to such a file when
another user planted it: the script then fails instead.) Two runs at once
also share it.

The three directories are writable by everyone: their mode is
`drwxrwxrwt`, `rwx` for all, with the sticky bit `t`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
version="$1"
echo "release ${version}" >/tmp/release.log
cat /tmp/release.log
```

bashq reports both uses of the path:

```text
release.sh:4:28 warning /tmp/release.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
release.sh:5:5 warning /tmp/release.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
```

If someone else created `/tmp/release.log` first, as a link to your
`~/.bashrc`, the script follows the link (unless Linux refuses it, as said
above): it prints `release 1.2`, exits
with 0, and your `~/.bashrc` now holds `release 1.2`.

A file created first is what the script reads, and here runs:

```bash
#!/usr/bin/env bash
set -euo pipefail
[[ -f /tmp/release.env ]] || echo "target=staging" >/tmp/release.env
source /tmp/release.env
echo "deploying to ${target}"
```

bashq reports the path three times. If someone else wrote
`target=prod; touch pwned` to `/tmp/release.env` first, the script deploys
to `prod`, and runs their `touch pwned` too.

Two runs at once share the file: the first one releases the version of the
second.

```bash
#!/usr/bin/env bash
set -euo pipefail
echo "$1" >/tmp/release.version
sleep 0.6
echo "releasing $(cat /tmp/release.version)"
```

Started with `1.0`, then with `2.0` while the first still sleeps, the
first run prints `releasing 2.0`.

## How to fix it

Make the file or directory with `mktemp`: a new name every run, that only
you can read and write. Remove it with an `EXIT` trap.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
version="$1"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT
echo "release ${version}" >"${tmp}/release.log"
cat "${tmp}/release.log"
echo "${tmp}" >&2
```

`mktemp` makes it in `$TMPDIR` (`/tmp` when unset). Each run gets a new
directory, removed at the end by the trap. What `mktemp` makes, only its
owner can read and write: mode 700 for a directory, 600 for a file.

## What bashq reports

A path in `/tmp`, `/var/tmp` or `/dev/shm`, in an argument, an assignment
or a redirection:

```bash
#!/usr/bin/env bash
cp app.log /tmp/app.log
log=/tmp/app.log
echo x >/var/tmp/app.log
touch "/dev/shm/build-$$"
```

bashq reports each line, naming the path and its directory:

```text
forms.sh:2:12 warning /tmp/app.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
forms.sh:3:5 warning /tmp/app.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
forms.sh:4:9 warning /var/tmp/app.log is a fixed path in /var/tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
forms.sh:5:7 warning /dev/shm/build- is a fixed path in /dev/shm, where any user can create it first: make it with mktemp [hardcoded-tmp]
```

## What is not reported

The directories themselves (`cd /tmp`, `mktemp -p /tmp`), `mktemp`'s
templates (`mktemp /tmp/app.XXXXXX`), the default of an expansion
(`${TMPDIR:-/tmp}`), paths built from a variable (`"$tmp/out"`), and
heredoc bodies, which are text.

```bash
#!/usr/bin/env bash
cd /tmp
a="$(mktemp -p /tmp)"
b="$(mktemp /tmp/app.XXXXXX)"
c="${TMPDIR:-/tmp}/app.log"
echo x >"$tmp/out"
cat <<EOF
Logs are in /tmp/app.log.
EOF
```

bashq reports none of them.

## Resources

- [CWE-377: Insecure Temporary File](https://cwe.mitre.org/data/definitions/377.html)
- [GNU coreutils: mktemp invocation](https://www.gnu.org/software/coreutils/manual/html_node/mktemp-invocation.html)
