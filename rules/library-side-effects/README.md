[Documentation](../../docs/README.md) › [Rules](../README.md) › `library-side-effects`

# library-side-effects

| Reports | Default |
| --- | --- |
| a library runs code, sets options or changes directory when sourced | on |

## Why is this an issue?

A library runs code when a script sources it. A library should only define
functions and constants: anything else it runs at load time changes the
script that sources it, often without that script knowing: its shell
options, its directory, its traps, its file mode mask, or it ends it.

### Noncompliant code example

```bash
# Logging.

set -euo pipefail
LOG_FILE="${LOG_FILE:-app.log}"
exec 3>>"${LOG_FILE}"
log::info() { echo "info: $*" >&3; }
```

A script that sources this `lib/log.sh` gets `errexit`, `nounset` and
`pipefail`, so its next `false` stops it with status 1, and gets an
`app.log` created and opened on its file descriptor 3. bashq reports both
lines:

```text
lib/log.sh:3:1 warning set runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants [library-side-effects]
lib/log.sh:5:1 warning exec runs when a script sources this library: a library should only define functions and constants; move it into a function [library-side-effects]
```

## How to fix it

Move the code into a function the script calls when it wants it:
`log::init() { exec 3>>"${LOG_FILE}"; }`. Leave the shell options to the
script: it sets `set -euo pipefail` itself.

### Compliant solution

```bash
# Logging.

LOG_FILE="${LOG_FILE:-app.log}"
log::init() { exec 3>>"${LOG_FILE}"; }
log::info() { echo "info: $*" >&3; }
```

Sourcing it changes nothing until the script calls `log::init`: `errexit`
stays off, a `false` does not stop the script, and no `app.log` is made.
After `log::init`, `log::info "hello"` writes `info: hello` to `app.log`.

## What bashq reports

A library is a file with no shebang that defines at least one function and
does not read the script's arguments outside its functions. A file with
no shebang and no function, or one that runs `main "$@"`, is a script run
as `bash x.sh`, and is not checked.

Allowed at the top level of a library: function definitions, assignments
and declarations (`readonly`, `declare`, `export`), `source` and `.` of
other libraries, defaults (`: "${LEVEL:=info}"`), tests, and an include
guard (`[[ -n ${LOADED:-} ]] && return 0`). Anything else is reported, one
finding per top-level statement: `set`, `shopt`, `cd`, `trap`, `umask` and
`exit` with what they do to the script, other commands as code to move
into a function.

Each changes the script that sources the library:

```bash
lib::f() { :; }
shopt -s nullglob
cd /
trap 'echo "trap: the library"' EXIT
umask 077
```

In the script, an unmatched `nothing*` now expands to nothing, `pwd`
prints `/`, `umask` prints `0077`, and on exit the library's trap runs in
place of the script's own. bashq reports each line with its effect:

```text
lib/effects.sh:2:1 warning shopt runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants [library-side-effects]
lib/effects.sh:3:1 warning cd runs when a script sources this library: it changes the directory of every script that does; a library should only define functions and constants [library-side-effects]
lib/effects.sh:4:1 warning trap runs when a script sources this library: it replaces the traps of every script that does; a library should only define functions and constants [library-side-effects]
lib/effects.sh:5:1 warning umask runs when a script sources this library: it changes the file mode mask of every script that does; a library should only define functions and constants [library-side-effects]
```

An `exit` in a library ends the script that sources it: without `jq` on
the `PATH`, the `source` of this library ends the script, with status 0,
before its next line.

```bash
lib::f() { :; }
command -v jq >/dev/null || exit 0
```

```text
lib/jq.sh:2:1 warning exit runs when a script sources this library: it ends the run of every script that does; a library should only define functions and constants [library-side-effects]
```

## What is not reported

A script, and the top level a library is allowed:

```bash
set -euo pipefail
main() { echo "main"; }
main "$@"
```

```bash
[[ -n ${OK_LOADED:-} ]] && return 0
readonly OK_LOADED=1
COUNT=$(( ${COUNT:-0} + 1 ))
: "${LEVEL:=info}"
export LEVEL
ok::f() { :; }
```

The include guard stops a second `source`: sourced twice, the library
counts 1. The default sets `LEVEL` to `info`, and keeps `debug` when the
script set it first.

## Resources

- [Bash manual: Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins):
  `.` (`source`) reads and runs the commands of the file in the current
  shell
- [Google Shell Style Guide: Function Location](https://google.github.io/styleguide/shellguide.html#function-location)
