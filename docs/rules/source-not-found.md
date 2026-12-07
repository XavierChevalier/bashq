[Documentation](../README.md) › [Rules](README.md) › `source-not-found`

# source-not-found

| Reports | Default |
| --- | --- |
| a file sourced from the script's directory does not exist | on |

`source` or `.` reads a file from the script's own directory, and the file
is not there: it was renamed, moved, or never committed. The script fails
at that line. With `set -e` it stops; without, it goes on with none of the
file's functions and variables, and fails further on, far from the cause.
ShellCheck does not tell it apart: it gives any file it does not follow
SC1091, at info level, which `-S warning` hides, and with `-x` it resolves
the path from the current directory: run from another directory that has a
`lib/log.sh`, it finds nothing wrong.

```text
deploy.sh:4:1 warning lib/log.sh is sourced from the script's directory but does not exist: the script fails at this line; fix the path [source-not-found]
```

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

Not reported:

- a path with any other expansion (`"$LIB_DIR/log.sh"` from the
  environment, `"lib/$name.sh"`), a glob, or a variable set twice, in a
  branch, read from input, or also set by a file the script sources;
- in a library (no shebang), a variable of its top level used in its
  functions: they run when the caller calls them, after it may have set a
  global of the same name;
- a relative path (`source lib/log.sh` reads from the current directory:
  [`source-from-untrusted`](source-from-untrusted.md) reports it), an absolute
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

**Fix it.** Correct the path, or commit the file. When the file may be
missing on purpose, test it first:

```bash
if [[ -f "${SCRIPT_DIR}/config.sh" ]]; then
  source "${SCRIPT_DIR}/config.sh"
fi
```
