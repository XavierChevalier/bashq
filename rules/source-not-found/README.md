[Documentation](../../docs/README.md) › [Rules](../README.md) › `source-not-found`

# source-not-found

| Reports | Default |
| --- | --- |
| a file sourced from the script's directory does not exist | on |

## Why is this an issue?

`source` or `.` reads a file from the script's own directory, and the file
is not there: it was renamed, moved, or never committed. The script fails
at that line. With `set -e` it stops; without, it goes on with none of the
file's functions and variables, and fails further on, far from the cause.
ShellCheck does not tell it apart: it gives any file it does not follow
SC1091, at info level, which `-S warning` hides, and with `-x` it resolves
the path from the current directory: run from another directory that has a
`lib/log.sh`, it finds nothing wrong.

### Noncompliant code example

`project/deploy.sh`:

```bash
#!/usr/bin/env bash
set -e
source "${BASH_SOURCE%/*}/lib/log.sh"
log::info "deploying"
echo "deployed"
```

`project/lib/log.sh` does not exist. With `set -e` the script stops at the
`source`, with `No such file or directory` and status 1; without it, it goes
on, fails at the call of `log::info` with `command not found`, prints
`deployed`, and reports success.

```text
project/deploy.sh:3:1 warning lib/log.sh is sourced from the script's directory but does not exist: the script fails at this line; fix the path [source-not-found]
```

ShellCheck reports the missing file as it reports any file it does not
follow: SC1091 `Not following: ./lib/log.sh`, at info level, with or
without `-x`, and `-S warning` hides it.

## How to fix it

Correct the path, or commit the file. When the file may be missing on
purpose, test it first.

### Compliant solution

`project/deploy.sh`:

```bash
#!/usr/bin/env bash
set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "${SCRIPT_DIR}/lib/log.sh"
if [[ -f "${SCRIPT_DIR}/config.sh" ]]; then
  source "${SCRIPT_DIR}/config.sh"
fi
log::info "deploying"
echo "deployed"
```

and `project/lib/log.sh`, committed:

```bash
log::info() { echo "info: $*"; }
```

The script logs and deploys; with no `config.sh`, it skips it.

## What bashq reports

The path is resolved from the directory of the analysed file, on disk, when
it starts with an anchor to that directory and goes on with literal text:

| Anchor | Example |
| --- | --- |
| `BASH_SOURCE` | `"${BASH_SOURCE%/*}/lib/log.sh"`, `"${BASH_SOURCE[0]%/*}/…"`, `"$(dirname "${BASH_SOURCE[0]}")/…"`, `"$(dirname "$BASH_SOURCE")/…"` |
| `$0`, in a file with a shebang | `"$(dirname "$0")/…"`, `"${0%/*}/…"` |
| `cd … && pwd`, `realpath`, `readlink -f` of one of these | `"$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/lib/log.sh"`, `"$(dirname "$(realpath "$0")")/…"` |
| a variable set once from one of these, by a statement of its own, at the top level or in the function that sources | `SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"`, then `source "$SCRIPT_DIR/lib/log.sh"` or `"${SCRIPT_DIR}/../lib/log.sh"` |

A file without a shebang may be sourced, and its `$0` is then the script
that sources it: `$0` is followed only in a file with one. The finding is
on the `source` command; the path it shows is relative to the script's
directory.

In `project/lib/where.sh`, sourced by `project/main.sh` with
`source "${BASH_SOURCE%/*}/lib/where.sh"`, `$0` names `main.sh`, and
only `BASH_SOURCE` names `where.sh`.

`source … || exit 1` still stops the script, with status 1: it is
reported. `|| true` goes on, even with `set -e`, and is not. Here only
`lib/a.sh` is reported:

```bash
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/a.sh" || exit 1
source "${BASH_SOURCE%/*}/lib/b.sh" || true
```

## What is not reported

- a path with any other expansion (`"$LIB_DIR/log.sh"` from the
  environment, `"lib/$name.sh"`), a glob, or a variable set twice, in a
  branch, read from input, or also set by a file the script sources;
- in a library (no shebang), a variable of its top level used in its
  functions: they run when the caller calls them, after it may have set a
  global of the same name;
- a relative path (`source lib/log.sh` reads from the current directory:
  [`source-from-untrusted`](../source-from-untrusted/README.md) reports it), an absolute
  path (it exists on the machine that runs the script, not in the
  repository), a process substitution;
- shell code embedded in a workflow, a Dockerfile or a Makefile, which has
  no directory of its own, and a file analysed through a symlink, which may
  run from the directory of the link;
- a source whose failure is handled or expected: `source … || true`,
  `if source …`, `source … && …`, and `source … 2>/dev/null`, which only
  hides the message (with `set -e` the script still stops). With
  `source … || exit 1` the script still stops: it is reported;
- a file the script tests or writes: `[[ -f $f ]] && source "$f"`, a test
  of its directory, `curl -o "$DIR/log.sh"`, `./configure > env.sh`, or a
  command given the same path;
- a file that is not meant to be committed: a hidden file or directory
  (`.env`, `.venv/bin/activate`), a virtualenv's `activate`,
  `node_modules`, a file with a template next to it (`config.sh.example`,
  `config.sample.sh`, `env.sh.in`…), a file a `.gitignore` of the
  repository matches, a file outside the git repository of the script, a
  file in an empty directory (a submodule not checked out).

`2>/dev/null` only hides the message: with `set -e`, the script stops,
silently, with status 1.

A relative path, `source lib/log.sh`, is read from the current directory,
not the script's: run from `elsewhere/`, `project/run.sh` sources
`elsewhere/lib/log.sh`.

A script run through a symlink sources from the directory of the link:
with `bin/tool` a link to `project/tool.sh`, `bash bin/tool` sources
`bin/lib/log.sh`, not `project/lib/log.sh`.

ShellCheck `-x` resolves the path from the current directory: run from a
directory with a `lib/log.sh`, it finds nothing wrong in a script whose
own `lib/log.sh` is missing.

## Resources

- [Bash manual: `source`](https://www.gnu.org/software/bash/manual/bash.html#index-source)
- [ShellCheck SC1091](https://www.shellcheck.net/wiki/SC1091): Not following
  a sourced file.
