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

```bash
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
with no file: it prints `release: copied`. The script ends with the
status of `log`, 0, a success. bashq reports both calls:

```text
release.sh:8:1 warning copy reads $2 but is called with 1 arguments: pass them all, or give $2 a default [argument-count-mismatch]
release.sh:9:1 warning log is called with 2 arguments but reads only up to $1: remove the extra ones, or use them [argument-count-mismatch]
```

A missing argument is an empty string, and a function reads it without
error: `f() { printf "[%s][%s]\n" "$1" "$2"; }; f a` prints `[a][]` and
succeeds. Only `set -u` stops there, when the function reads the
parameter: bash prints `$2: unbound variable` and stops, before the next
command, with a status that is not 0 (its value varies across bash
versions).

## How to fix it

Pass what the function reads, remove what it ignores, or make the
parameter optional on purpose: `local level="${2:-info}"`.

### Compliant solution

```bash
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

`cp` copies `dist.tar.gz` to `backup.tar.gz`, and the log says
`release: copied dist.tar.gz`.

A default makes the parameter optional, under `set -u` too:

```bash
#!/usr/bin/env bash
set -u
log() {
  local level="${2:-info}"
  echo "${level}: $1"
}
log "started"
log "failed" error
```

It prints `info: started`, then `error: failed`.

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

```bash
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

A function that reads all its arguments (`$*`, `$#`, `shift`) takes any
number of them:

```bash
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

`say` prints `a`, then `rest: b c`; `count` prints `3 a`.

A call through another command is not checked: `with_retry` may add
arguments of its own.

```bash
#!/usr/bin/env bash
copy() {
  cp -- "$1" "$2"
}
with_retry() {
  "$@" || "$@"
}
with_retry copy dist.tar.gz
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions)
  and [Positional Parameters](https://www.gnu.org/software/bash/manual/bash.html#Positional-Parameters).
- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
  (`-u`).
