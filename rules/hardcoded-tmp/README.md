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

The three directories are writable by everyone (`rwx` for all, with the
sticky bit `t`):

```console
$ stat -c '%A %n' /tmp /var/tmp /dev/shm
drwxrwxrwt /tmp
drwxrwxrwt /var/tmp
drwxrwxrwt /dev/shm
```

### Noncompliant code example

```bash file=release.sh
#!/usr/bin/env bash
set -euo pipefail
version="$1"
echo "release ${version}" >/tmp/release.log
cat /tmp/release.log
```

The examples below do not touch the real `/tmp`: they run a copy of each
script whose `/tmp/` is `public/`, a directory as open as `/tmp`, and play
both users with one account (a second one needs root; with one user, the
link is always followed).

```console
$ mkdir public && chmod 1777 public
$ bashq check --rule hardcoded-tmp release.sh
release.sh:4:28 warning /tmp/release.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
release.sh:5:5 warning /tmp/release.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]

✗ 2 issues: hardcoded-tmp 2 (1 file, 0 functions)
$ sed "s#/tmp/#$PWD/public/#g" release.sh >public-release.sh
```

Someone else created `release.log` first, as a link to your `~/.bashrc`:
the script overwrites it.

```console
$ mkdir home && echo "my settings" >home/.bashrc
$ ln -s "$PWD/home/.bashrc" public/release.log
$ bash public-release.sh 1.2; echo "exit status: $?"
release 1.2
exit status: 0
$ cat home/.bashrc
release 1.2
```

A file created first is what the script reads, and here runs:

```bash file=cache.sh
#!/usr/bin/env bash
set -euo pipefail
[[ -f /tmp/release.env ]] || echo "target=staging" >/tmp/release.env
source /tmp/release.env
echo "deploying to ${target}"
```

```console
$ bashq check --rule hardcoded-tmp cache.sh
cache.sh:3:7 warning /tmp/release.env is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
cache.sh:3:53 warning /tmp/release.env is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
cache.sh:4:8 warning /tmp/release.env is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]

✗ 3 issues: hardcoded-tmp 3 (1 file, 0 functions)
$ echo 'target=prod; touch pwned' >public/release.env
$ sed "s#/tmp/#$PWD/public/#g" cache.sh >public-cache.sh && bash public-cache.sh
deploying to prod
$ ls pwned
pwned
```

Two runs at once share the file: the first one releases the version of the
second.

```bash file=slow.sh
#!/usr/bin/env bash
set -euo pipefail
echo "$1" >/tmp/release.version
sleep 0.6
echo "releasing $(cat /tmp/release.version)"
```

```console
$ sed "s#/tmp/#$PWD/public/#g" slow.sh >public-slow.sh
$ bash public-slow.sh 1.0 >first.out & sleep 0.2; bash public-slow.sh 2.0 >second.out; wait; cat first.out
releasing 2.0
```

## How to fix it

Make the file or directory with `mktemp`: a new name every run, that only
you can read and write. Remove it with an `EXIT` trap.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
set -euo pipefail
version="$1"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT
echo "release ${version}" >"${tmp}/release.log"
cat "${tmp}/release.log"
echo "${tmp}" >&2
```

`mktemp` uses `$TMPDIR`, here `public/`. Each run gets a new directory,
removed at the end:

```console
$ bashq check --rule hardcoded-tmp release.sh
✓ No issues (1 file, 0 functions)
$ export TMPDIR="$PWD/public"
$ bash release.sh 1.2 2>dirs && bash release.sh 1.2 2>>dirs
release 1.2
release 1.2
$ sort -u dirs | wc -l
2
$ grep -c "^$PWD/public/" dirs
2
$ ls -d $(cat dirs) 2>/dev/null || echo "removed"
removed
```

What `mktemp` makes, only its owner can read and write:

```console
$ stat -c %a "$(mktemp -d)" "$(mktemp "$PWD/public/app.XXXXXX")"
700
600
$ unset TMPDIR
```

## What bashq reports

A path in `/tmp`, `/var/tmp` or `/dev/shm`, in an argument, an assignment
or a redirection:

```bash file=forms.sh
#!/usr/bin/env bash
cp app.log /tmp/app.log
log=/tmp/app.log
echo x >/var/tmp/app.log
touch "/dev/shm/build-$$"
```

```console
$ bashq check --rule hardcoded-tmp forms.sh
forms.sh:2:12 warning /tmp/app.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
forms.sh:3:5 warning /tmp/app.log is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
forms.sh:4:9 warning /var/tmp/app.log is a fixed path in /var/tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
forms.sh:5:7 warning /dev/shm/build- is a fixed path in /dev/shm, where any user can create it first: make it with mktemp [hardcoded-tmp]

✗ 4 issues: hardcoded-tmp 4 (1 file, 0 functions)
```

## What is not reported

The directories themselves (`cd /tmp`, `mktemp -p /tmp`), `mktemp`'s
templates (`mktemp /tmp/app.XXXXXX`), the default of an expansion
(`${TMPDIR:-/tmp}`), paths built from a variable (`"$tmp/out"`), and
heredoc bodies, which are text.

```bash file=quiet.sh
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

```console
$ bashq check --rule hardcoded-tmp quiet.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [CWE-377: Insecure Temporary File](https://cwe.mitre.org/data/definitions/377.html)
- [GNU coreutils: mktemp invocation](https://www.gnu.org/software/coreutils/manual/html_node/mktemp-invocation.html)
