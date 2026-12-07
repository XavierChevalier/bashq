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

The project's library is `project/lib/net.sh`, and the script
`project/release.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail
# Publishes the release.
. lib/net.sh
net::upload
```

Run from a directory where someone left a `lib/net.sh` of their own, the
script runs that planted code; run from a directory without the file, it
fails with `lib/net.sh: No such file or directory`.

A bare name is looked up in the `PATH` before the current directory:
`. config.sh` runs the `config.sh` of the first `PATH` directory that has
one, and the current directory's only when none has.

The shared temporary directories let any user create a file in them:
`/tmp`, `/var/tmp` and `/dev/shm` are writable by all (`drwxrwxrwt`), and
sticky: whoever creates a name first owns it. (Another user creating the
file is not run by the proof: it needs a second account.)

## How to fix it

Anchor the path to the script:
`source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"`, and keep the files
it sources in directories only their owner can write.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
# Publishes the release.
. "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"
net::upload
```

The script reads its own library, wherever it is run from.

The shorter `"${BASH_SOURCE%/*}/lib/net.sh"` fails when the script is run
as `bash release.sh` from its own directory: `${BASH_SOURCE%/*}` is then
`release.sh` itself, and bash says `release.sh/lib/net.sh: Not a
directory`.

## What bashq reports

`source` or `.` of a file in `/tmp`, `/var/tmp` or `/dev/shm`, or of a
relative path, a bare name included:

```bash
source /tmp/env.sh
. /var/tmp/x.sh
source /dev/shm/y
source ./lib.sh
source "lib/$name.sh"
. config.sh
```

```text
sources.sh:1:1 warning source sources /tmp/env.sh, which any user can write: source files the script owns [source-from-untrusted]
sources.sh:4:1 warning source sources ./lib.sh from the current directory, not from the script's: anchor it, source "$(dirname "${BASH_SOURCE[0]}")/lib.sh" [source-from-untrusted]
```

## What is not reported

Absolute paths (`/etc/os-release`), the home directory (`~/.bashrc`), and
paths that start with an expansion, which anchor the file to the script or
are not judged: `"$(dirname "$0")/lib.sh"`, `"${BASH_SOURCE%/*}/lib.sh"`,
`"$SCRIPT_DIR/lib.sh"`, `"$HOME/.env"`.

```bash
. /etc/os-release
source ~/.bashrc
source "$(dirname "$0")/lib.sh"
source "${BASH_SOURCE%/*}/lib.sh"
source "$SCRIPT_DIR/lib.sh"
source "$HOME/.env"
```

## Resources

- [Bash manual: Bourne Shell Builtins, `.` and `source`](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins):
  a file name without a slash is searched in the `PATH`.
