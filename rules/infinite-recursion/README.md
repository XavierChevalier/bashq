[Documentation](../../docs/README.md) › [Rules](../README.md) › `infinite-recursion`

# infinite-recursion

| Reports | Default |
| --- | --- |
| a function calls itself with no condition | on, error |

## Why is this an issue?

A function calls itself on every path: no condition decides when to stop,
so every call makes another one. Bash has no limit of its own on the depth
of calls (unless `FUNCNEST` is set): the script runs until bash runs out of
stack and is killed by SIGSEGV, status 139.
The severity is `error`.

### Noncompliant code example

`backup.sh`:

```bash
#!/usr/bin/env bash
retry() {
  echo "try $1"
  : "copy the backup"
  retry "$(( $1 + 1 ))"
}
retry 1
```

```text
backup.sh:5:3 error retry calls itself on every path: it never stops; return before the call when the work is done [infinite-recursion]
```

The script prints `try 1`, `try 2`, `try 3` and goes on: with a small
stack (`ulimit -s 1024`), it makes more than a hundred tries, then bash is
killed by SIGSEGV and exits with status 139.

## How to fix it

Return before the call when the work is done, or write a loop.

### Compliant solution

```bash
#!/usr/bin/env bash
retry() {
  [[ $1 -le 0 ]] && return
  echo "try $1"
  retry "$(( $1 - 1 ))"
}
retry 3
```

The script prints `try 3`, `try 2`, `try 1` and exits with status 0, even
with the small stack.

## What bashq reports

A function that calls itself as one of its own statements, not inside an
`if`, a `case`, a loop or a `&&` / `||` list, with no `return`, `exit` or
`exec` before the call.

## What is not reported

- a call inside an `if`, a `case`, a loop or a `&&` / `||` list: the
  condition may stop it;
- a call after a guard, even a conditional one
  (`[[ $1 -le 0 ]] && return`), as in the compliant solution;
- a call in the background (`spawn &`).

```bash
#!/usr/bin/env bash
walk() {
  if [[ -d $1 ]]; then walk "$1/.."; fi
  case $1 in /*) walk "${1%/*}" ;; esac
  for d in "$1"/*/; do walk "$d"; done
  [[ $1 == / ]] || walk "${1%/*}"
}
spawn() {
  spawn &
}
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions):
  `FUNCNEST`, and "By default, no limit is placed on the number of
  recursive calls."
