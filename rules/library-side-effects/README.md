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

```bash file=lib/log.sh
# Logging.

set -euo pipefail
LOG_FILE="${LOG_FILE:-app.log}"
exec 3>>"${LOG_FILE}"
log::info() { echo "info: $*" >&3; }
```

A script that sources it gets `errexit`, `nounset` and `pipefail`, so its
`false` now stops it, and gets an `app.log` opened on its file
descriptor 3:

```console
$ bashq check --rule library-side-effects lib/log.sh
lib/log.sh:3:1 warning set runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants [library-side-effects]
lib/log.sh:5:1 warning exec runs when a script sources this library: a library should only define functions and constants; move it into a function [library-side-effects]

✗ 2 issues: library-side-effects 2 (1 file, 1 function)
$ bash -c 'source lib/log.sh; shopt -qo errexit nounset pipefail && echo "errexit, nounset, pipefail: on"'
errexit, nounset, pipefail: on
$ bash -c 'source lib/log.sh; false; echo "after false"'; echo "exit status: $?"
exit status: 1
$ rm -f app.log; bash -c 'source lib/log.sh; readlink /proc/$$/fd/3' | sed 's|.*/||'; ls app.log
app.log
app.log
```

## How to fix it

Move the code into a function the script calls when it wants it:
`log::init() { exec 3>>"${LOG_FILE}"; }`. Leave the shell options to the
script: it sets `set -euo pipefail` itself.

### Compliant solution

```bash file=lib/log.sh
# Logging.

LOG_FILE="${LOG_FILE:-app.log}"
log::init() { exec 3>>"${LOG_FILE}"; }
log::info() { echo "info: $*" >&3; }
```

Sourcing it changes nothing until the script calls `log::init`:

```console
$ bashq check --rule library-side-effects lib/log.sh
✓ No issues (1 file, 2 functions)
$ rm -f app.log; bash -c 'source lib/log.sh; shopt -qo errexit || echo "errexit: off"; false; echo "after false"'; ls app.log 2>/dev/null || echo "no app.log"
errexit: off
after false
no app.log
$ bash -c 'source lib/log.sh; log::init; log::info "hello"'; cat app.log
info: hello
```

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

```bash file=lib/effects.sh
lib::f() { :; }
shopt -s nullglob
cd /
trap 'echo "trap: the library"' EXIT
umask 077
```

```console
$ bashq check --rule library-side-effects lib/effects.sh
lib/effects.sh:2:1 warning shopt runs when a script sources this library: it changes the shell options of every script that does; a library should only define functions and constants [library-side-effects]
lib/effects.sh:3:1 warning cd runs when a script sources this library: it changes the directory of every script that does; a library should only define functions and constants [library-side-effects]
lib/effects.sh:4:1 warning trap runs when a script sources this library: it replaces the traps of every script that does; a library should only define functions and constants [library-side-effects]
lib/effects.sh:5:1 warning umask runs when a script sources this library: it changes the file mode mask of every script that does; a library should only define functions and constants [library-side-effects]

✗ 4 issues: library-side-effects 4 (1 file, 1 function)
$ bash -c 'trap "echo \"trap: the script\"" EXIT; source lib/effects.sh; echo "nothing*: [" nothing* "]"; pwd; umask'
nothing*: [ ]
/
0077
trap: the library
```

An `exit` in a library ends the script that sources it:

```bash file=lib/jq.sh
lib::f() { :; }
command -v jq >/dev/null || exit 0
```

```console
$ bashq check --rule library-side-effects lib/jq.sh
lib/jq.sh:2:1 warning exit runs when a script sources this library: it ends the run of every script that does; a library should only define functions and constants [library-side-effects]

✗ 1 issue: library-side-effects 1 (1 file, 1 function)
$ bash -c 'PATH=/nonexistent; source lib/jq.sh; echo "after source"'; echo "exit status: $?"
exit status: 0
```

## What is not reported

A script, and the top level a library is allowed:

```bash file=main.sh
set -euo pipefail
main() { echo "main"; }
main "$@"
```

```bash file=lib/ok.sh
[[ -n ${OK_LOADED:-} ]] && return 0
readonly OK_LOADED=1
COUNT=$(( ${COUNT:-0} + 1 ))
: "${LEVEL:=info}"
export LEVEL
ok::f() { :; }
```

The include guard stops a second `source`, and a default keeps the value
the script gave:

```console
$ bashq check --rule library-side-effects main.sh lib/ok.sh
✓ No issues (2 files, 2 functions)
$ bash -c 'source lib/ok.sh; source lib/ok.sh; echo "count: $COUNT, level: $LEVEL"'
count: 1, level: info
$ bash -c 'LEVEL=debug; source lib/ok.sh; echo "level: $LEVEL"'
level: debug
```

## Resources

- [Bash manual: Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins):
  `.` (`source`) reads and runs the commands of the file in the current
  shell
- [Google Shell Style Guide: Function Location](https://google.github.io/styleguide/shellguide.html#function-location)
