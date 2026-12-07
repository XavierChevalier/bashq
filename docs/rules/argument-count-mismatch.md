[Documentation](../README.md) › [Rules](README.md) › `argument-count-mismatch`

# argument-count-mismatch

| Reports | Default |
| --- | --- |
| a call passes more or fewer arguments than the function reads | on |

A call passes more arguments than the function reads, or fewer than it
needs. Bash checks neither: extra arguments are dropped, missing ones are
empty strings (only `set -u` stops at one, when the function reads it).

```text
release.sh:31:3 warning copy reads $2 but is called with 1 arguments: pass them all, or give $2 a default [argument-count-mismatch]
release.sh:40:3 warning log is called with 2 arguments but reads only up to $1: remove the extra ones, or use them [argument-count-mismatch]
```

Only what can be counted for sure is checked:

- the function takes a fixed number of arguments: it reads none of `$@`,
  `$*`, `$#`, `${!i}`, and does not call `shift`, `set`, `getopts` or
  `eval` (which reads parameters inside strings);
- it is defined once among the files loaded with the call (the calling
  file and the files it sources, transitively): a function defined in two
  branches of an `if`, or a command of the same name in an unrelated
  script, is not checked;
- the call names the function directly (`copy a b`, not `with_retry copy a b`).

Too many: the call passes more words that are surely one argument each (a
literal, or a double-quoted word that is not `"$@"` nor `"${a[@]}"`) than
the highest `$N` the function reads.

Too few: every argument of the call can be counted (no unquoted `$x`, no
glob, no array), and no call anywhere passes the parameter. A parameter is
optional, and never reported, when the function tests it (`[[ -n $2 ]]`),
gives it a default or takes its length (`${2:-}`, `${2:?}`, `${#2}`), or
passes it whole to another function of the project (`inner "$2"`), which
decides; and when some call passes it (`usage 1` makes `usage` alone fine).

**Fix it.** Pass what the function reads, remove what it ignores, or make
the parameter optional on purpose: `local level="${2:-info}"`.
