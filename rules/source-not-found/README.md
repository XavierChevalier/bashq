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

```bash file=project/deploy.sh
#!/usr/bin/env bash
set -e
source "${BASH_SOURCE%/*}/lib/log.sh"
log::info "deploying"
echo "deployed"
```

`project/lib/log.sh` does not exist. With `set -e` the script stops at the
`source`; without it, it goes on, fails at the call, and reports success:

```console
$ bashq check --rule source-not-found project/deploy.sh
project/deploy.sh:3:1 warning lib/log.sh is sourced from the script's directory but does not exist: the script fails at this line; fix the path [source-not-found]

✗ 1 issue: source-not-found 1 (1 file, 0 functions)
$ bash project/deploy.sh; echo "exit status: $?"
project/deploy.sh: line 3: project/lib/log.sh: No such file or directory
exit status: 1
$ sed '/^set -e$/d' project/deploy.sh >project/no-errexit.sh
$ bash project/no-errexit.sh; echo "exit status: $?"
project/no-errexit.sh: line 2: project/lib/log.sh: No such file or directory
project/no-errexit.sh: line 3: log::info: command not found
deployed
exit status: 0
```

ShellCheck reports the missing file as it reports any file it does not
follow, at info level, and `-S warning` hides it:

```console requires=shellcheck
$ cd project
$ shellcheck -f gcc deploy.sh
deploy.sh:3:…: note: Not following: ./lib/log.sh … [SC1091]
$ shellcheck -f gcc -x deploy.sh
deploy.sh:3:…: note: Not following: ./lib/log.sh…does not exist… [SC1091]
$ shellcheck -x -S warning deploy.sh; echo "exit status: $?"
exit status: 0
$ cd ..
```

## How to fix it

Correct the path, or commit the file. When the file may be missing on
purpose, test it first.

### Compliant solution

```bash file=project/deploy.sh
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

```bash file=project/lib/log.sh
log::info() { echo "info: $*"; }
```

```console
$ bashq check --rule source-not-found project/deploy.sh
✓ No issues (1 file, 0 functions)
$ bash project/deploy.sh; echo "exit status: $?"
info: deploying
deployed
exit status: 0
```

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

```bash file=project/lib/where.sh
echo "\$0=${0##*/} BASH_SOURCE=${BASH_SOURCE[0]##*/}"
```

```bash file=project/main.sh
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/where.sh"
```

```console
$ bash project/main.sh
$0=main.sh BASH_SOURCE=where.sh
```

`source … || exit 1` still stops the script: it is reported. `|| true`
goes on, and is not:

```bash file=handled/deploy.sh
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/a.sh" || exit 1
source "${BASH_SOURCE%/*}/lib/b.sh" || true
```

```console
$ bashq check --rule source-not-found handled/deploy.sh
handled/deploy.sh:2:1 warning lib/a.sh is sourced from the script's directory but does not exist: the script fails at this line; fix the path [source-not-found]

✗ 1 issue: source-not-found 1 (1 file, 0 functions)
$ bash -c 'source ./missing.sh || exit 1; echo "went on"' 2>/dev/null; echo "exit status: $?"
exit status: 1
$ bash -c 'set -e; source ./missing.sh || true; echo "went on"' 2>/dev/null; echo "exit status: $?"
went on
exit status: 0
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
silently:

```console
$ bash -c 'set -e; source ./missing.sh 2>/dev/null; echo "went on"'; echo "exit status: $?"
exit status: 1
```

A relative path is read from the current directory, not the script's:

```bash file=project/run.sh
#!/usr/bin/env bash
source lib/log.sh
```

```console
$ mkdir -p elsewhere/lib && echo 'echo "from the current directory"' >elsewhere/lib/log.sh
$ cd elsewhere && bash ../project/run.sh; cd ..
from the current directory
```

A script run through a symlink sources from the directory of the link:

```bash file=project/tool.sh
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/log.sh"
log::info "from the project"
```

```console
$ mkdir -p bin/lib && echo 'log::info() { echo "bin lib: $*"; }' >bin/lib/log.sh
$ ln -s ../project/tool.sh bin/tool && bash bin/tool
bin lib: from the project
```

ShellCheck `-x` resolves the path from the current directory: run from a
directory with a `lib/log.sh`, it finds nothing wrong in a script whose
own `lib/log.sh` is missing:

```bash file=missing/run.sh
#!/usr/bin/env bash
source "${BASH_SOURCE%/*}/lib/log.sh"
```

```console requires=shellcheck
$ cd elsewhere && shellcheck -x ../missing/run.sh; echo "exit status: $?"; cd ..
exit status: 0
```

## Resources

- [Bash manual: `source`](https://www.gnu.org/software/bash/manual/bash.html#index-source)
- [ShellCheck SC1091](https://www.shellcheck.net/wiki/SC1091): Not following
  a sourced file.
