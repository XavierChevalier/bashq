[Documentation](../../docs/README.md) › [Rules](../README.md) › `source-from-untrusted`

# source-from-untrusted

| Reports | Default |
| --- | --- |
| a file in /tmp or the current directory is sourced | on |

## Why is this an issue?

`source` or `.` runs the code of a file that is not under the script's
control:

- a relative path, `source ./lib.sh`, `. lib/net.sh`, resolves from the
  current directory, not from the script's: run from elsewhere, the script
  reads another file, or the one an attacker left there. A bare name
  (`. config.sh`) is searched in the `PATH` first;
- a file in `/tmp`, `/var/tmp` or `/dev/shm`, where any user can create it
  first, with the code they want.

### Noncompliant code example

The project's library is `project/lib/net.sh`. Someone left a
`lib/net.sh` of their own in `elsewhere/`:

<!--
```bash file=project/lib/net.sh
net::upload() { echo "the project's upload"; }
```

```bash file=elsewhere/lib/net.sh
net::upload() { echo "planted"; }
```
-->

```bash file=project/release.sh
#!/usr/bin/env bash
set -euo pipefail
# Publishes the release.
. lib/net.sh
net::upload
```

Run from `elsewhere/`, the script runs the planted code; run from a
directory without the file, it fails:

```console
$ bashq check --rule source-from-untrusted project/release.sh
project/release.sh:4:1 warning . sources lib/net.sh from the current directory, not from the script's: anchor it, . "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh" [source-from-untrusted]

✗ 1 issue: source-from-untrusted 1 (1 file, 0 functions)
$ (cd elsewhere && bash ../project/release.sh)
planted
$ mkdir -p empty && (cd empty && bash ../project/release.sh; echo "exit status: $?")
…lib/net.sh: No such file or directory
exit status: 1
```

A bare name is looked up in the `PATH` before the current directory:

```console
$ mkdir -p on-path && echo 'echo "from the PATH"' >on-path/config.sh
$ echo 'echo "from the current directory"' >config.sh
$ PATH="$PWD/on-path:$PATH" bash -c '. config.sh'
from the PATH
$ bash -c '. config.sh'
from the current directory
```

The shared temporary directories let any user create a file in them:
they are writable by all (`rwx` for others), and sticky (`t`): whoever
creates a name first owns it.

```console
$ stat -c '%A %n' /tmp /var/tmp /dev/shm
drwxrwxrwt /tmp
drwxrwxrwt /var/tmp
drwxrwxrwt /dev/shm
```

Another user creating the file in `/tmp` is not run here: it needs a second
account.

## How to fix it

Anchor the path to the script:
`source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"`, and keep the files
it sources in directories only their owner can write.

### Compliant solution

```bash file=project/release.sh
#!/usr/bin/env bash
set -euo pipefail
# Publishes the release.
. "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"
net::upload
```

The script reads its own library, wherever it is run from:

```console
$ bashq check --rule source-from-untrusted project/release.sh
✓ No issues (1 file, 0 functions)
$ (cd elsewhere && bash ../project/release.sh)
the project's upload
$ (cd project && bash release.sh)
the project's upload
```

The shorter `"${BASH_SOURCE%/*}/lib/net.sh"` fails when the script is run
as `bash release.sh` from its own directory: `${BASH_SOURCE%/*}` is then
`release.sh` itself.

```console
$ sed -i 's|"$(dirname "${BASH_SOURCE\[0\]}")/lib/net.sh"|"${BASH_SOURCE%/*}/lib/net.sh"|' project/release.sh
$ grep '^\.' project/release.sh
. "${BASH_SOURCE%/*}/lib/net.sh"
$ (cd project && bash release.sh; echo "exit status: $?")
…release.sh/lib/net.sh: Not a directory
exit status: 1
```

## What bashq reports

`source` or `.` of a file in `/tmp`, `/var/tmp` or `/dev/shm`, or of a
relative path, a bare name included:

```bash file=sources.sh
source /tmp/env.sh
. /var/tmp/x.sh
source /dev/shm/y
source ./lib.sh
source "lib/$name.sh"
. config.sh
```

```console
$ bashq check --rule source-from-untrusted sources.sh
sources.sh:1:1 warning source sources /tmp/env.sh, which any user can write: source files the script owns [source-from-untrusted]
sources.sh:2:1 warning . sources /var/tmp/x.sh, which any user can write: source files the script owns [source-from-untrusted]
sources.sh:3:1 warning source sources /dev/shm/y, which any user can write: source files the script owns [source-from-untrusted]
sources.sh:4:1 warning source sources ./lib.sh from the current directory, not from the script's: anchor it, source "$(dirname "${BASH_SOURCE[0]}")/lib.sh" [source-from-untrusted]
sources.sh:5:1 warning source sources lib/$name.sh from the current directory, not from the script's: anchor it, source "$(dirname "${BASH_SOURCE[0]}")/lib/$name.sh" [source-from-untrusted]
sources.sh:6:1 warning . sources config.sh from the current directory, not from the script's: anchor it, . "$(dirname "${BASH_SOURCE[0]}")/config.sh" [source-from-untrusted]

✗ 6 issues: source-from-untrusted 6 (1 file, 0 functions)
```

## What is not reported

Absolute paths (`/etc/os-release`), the home directory (`~/.bashrc`), and
paths that start with an expansion, which anchor the file to the script or
are not judged: `"$(dirname "$0")/lib.sh"`, `"${BASH_SOURCE%/*}/lib.sh"`,
`"$SCRIPT_DIR/lib.sh"`, `"$HOME/.env"`.

```bash file=sources.sh
. /etc/os-release
source ~/.bashrc
source "$(dirname "$0")/lib.sh"
source "${BASH_SOURCE%/*}/lib.sh"
source "$SCRIPT_DIR/lib.sh"
source "$HOME/.env"
```

```console
$ bashq check --rule source-from-untrusted sources.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Bourne Shell Builtins, `.` and `source`](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins):
  a file name without a slash is searched in the `PATH`.
