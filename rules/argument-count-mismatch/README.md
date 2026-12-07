[Documentation](../../docs/README.md) › [Rules](../README.md) › `argument-count-mismatch`

# argument-count-mismatch

| Reports | Default |
| --- | --- |
| a call passes more or fewer arguments than the function reads | on |

## Why is this an issue?

Bash checks neither count. A call that passes more arguments than the
function reads loses the extra ones without a word; a call that passes
fewer leaves the function's missing parameters empty strings, which go on
to the commands it runs. Only `set -u` stops at a missing one, and only
when the function reads it.

### Noncompliant code example

<!--
```bash run
echo archive >dist.tar.gz
```
-->

```bash file=release.sh
#!/usr/bin/env bash
copy() {
  cp -- "$1" "$2"
}
log() {
  echo "release: $1"
}
copy dist.tar.gz
log "copied" "dist.tar.gz"
```

`copy` gets one argument: `cp` gets an empty string for its target and
fails. `log` gets two: the second is dropped, and the log says "copied"
with no file. The script ends with the status of `log`, a success (the
message of `cp` varies with the coreutils):

```console
$ bashq check --rule argument-count-mismatch release.sh
release.sh:8:1 warning copy reads $2 but is called with 1 arguments: pass them all, or give $2 a default [argument-count-mismatch]
release.sh:9:1 warning log is called with 2 arguments but reads only up to $1: remove the extra ones, or use them [argument-count-mismatch]

✗ 2 issues: argument-count-mismatch 2 (1 file, 2 functions)
$ bash release.sh; echo "exit status: $?"
…
release: copied
exit status: 0
```

A missing argument is an empty string, and a function reads it without
error:

```console
$ bash -c 'f() { printf "[%s][%s]\n" "$1" "$2"; }; f a'; echo "exit status: $?"
[a][]
exit status: 0
```

Only `set -u` stops there, when the function reads the parameter (the
status of that stop varies across bash versions; it is not 0):

```console
$ bash -u -c 'f() { echo "[$1][$2]"; }; f a; echo after' || echo "stopped"
…$2: unbound variable
stopped
```

## How to fix it

Pass what the function reads, remove what it ignores, or make the
parameter optional on purpose: `local level="${2:-info}"`.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
copy() {
  cp -- "$1" "$2"
}
log() {
  echo "release: $1"
}
copy dist.tar.gz backup.tar.gz
log "copied dist.tar.gz"
```

```console
$ bashq check --rule argument-count-mismatch release.sh
✓ No issues (1 file, 2 functions)
$ bash release.sh; echo "exit status: $?"
release: copied dist.tar.gz
exit status: 0
$ cat backup.tar.gz
archive
```

A default makes the parameter optional, under `set -u` too:

```bash file=level.sh
#!/usr/bin/env bash
set -u
log() {
  local level="${2:-info}"
  echo "${level}: $1"
}
log "started"
log "failed" error
```

```console
$ bashq check --rule argument-count-mismatch level.sh
✓ No issues (1 file, 1 function)
$ bash level.sh
info: started
error: failed
```

## What bashq reports

Too many: the call passes more words that are surely one argument each (a
literal, or a double-quoted word that is not `"$@"` nor `"${a[@]}"`) than
the highest `$N` the function reads.

Too few: every argument of the call can be counted (no unquoted `$x`, no
glob, no array), and no call anywhere passes the parameter.

Only what can be counted for sure is checked:

- the function takes a fixed number of arguments: it reads none of `$@`,
  `$*`, `$#`, `${!i}`, and does not call `shift`, `set`, `getopts` or
  `eval` (which reads parameters inside strings);
- it is defined once among the files loaded with the call (the calling
  file and the files it sources, transitively): a function defined in two
  branches of an `if`, or a command of the same name in an unrelated
  script, is not checked;
- the call names the function directly (`copy a b`, not
  `with_retry copy a b`).

## What is not reported

A parameter is optional, and never reported, when the function tests it
(`[[ -n $2 ]]`), gives it a default or takes its length (`${2:-}`,
`${2:?}`, `${#2}`), or passes it whole to another function of the project
(`inner "$2"`), which decides; and when some call passes it (`usage 1`
makes `usage` alone fine):

```bash file=optional.sh
#!/usr/bin/env bash
greet() {
  if [[ -n $2 ]]; then echo "$1 $2"; else echo "$1"; fi
}
usage() {
  echo "usage: tool <file>" >&2
  exit "$1"
}
greet hello
usage
usage 1
```

```console
$ bashq check --rule argument-count-mismatch optional.sh
✓ No issues (1 file, 2 functions)
```

A function that reads all its arguments (`$*`, `$#`, `shift`) takes any
number of them:

```bash file=variadic.sh
#!/usr/bin/env bash
say() {
  echo "$1"
  shift
  echo "rest: $*"
}
count() {
  echo "$# $1"
}
say a b c
count a b c
```

```console
$ bashq check --rule argument-count-mismatch variadic.sh
✓ No issues (1 file, 2 functions)
$ bash variadic.sh
a
rest: b c
3 a
```

A call through another command is not checked: `with_retry` may add
arguments of its own.

```bash file=indirect.sh
#!/usr/bin/env bash
copy() {
  cp -- "$1" "$2"
}
with_retry() {
  "$@" || "$@"
}
with_retry copy dist.tar.gz
```

```console
$ bashq check --rule argument-count-mismatch indirect.sh
✓ No issues (1 file, 2 functions)
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
  and [Positional Parameters](https://www.gnu.org/software/bash/manual/bash.html#Positional-Parameters).
- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
  (`-u`).
