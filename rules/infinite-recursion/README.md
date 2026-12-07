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

```bash file=backup.sh
#!/usr/bin/env bash
retry() {
  echo "try $1"
  : "copy the backup"
  retry "$(( $1 + 1 ))"
}
retry 1
```

With a small stack (1 MiB) for a quick run, the script tries again and
again, then crashes:

```console
$ bashq check --rule infinite-recursion backup.sh
backup.sh:5:3 error retry calls itself on every path: it never stops; return before the call when the work is done [infinite-recursion]

✗ 1 issue: infinite-recursion 1 (1 file, 1 function)
$ { bash -c 'ulimit -c 0; ulimit -s 1024 && exec bash backup.sh' >tries.txt; } 2>/dev/null; echo "exit status: $?"
exit status: 139
$ head -n 3 tries.txt
try 1
try 2
try 3
$ [[ $(wc -l <tries.txt) -gt 100 ]] && echo "more than 100 tries"
more than 100 tries
```

## How to fix it

Return before the call when the work is done, or write a loop.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
retry() {
  [[ $1 -le 0 ]] && return
  echo "try $1"
  retry "$(( $1 - 1 ))"
}
retry 3
```

```console
$ bashq check --rule infinite-recursion backup.sh
✓ No issues (1 file, 1 function)
$ { bash -c 'ulimit -c 0; ulimit -s 1024 && exec bash backup.sh'; } 2>/dev/null; echo "exit status: $?"
try 3
try 2
try 1
exit status: 0
```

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

```bash file=kept.sh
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

```console
$ bashq check --rule infinite-recursion kept.sh
✓ No issues (1 file, 2 functions)
```

## Resources

- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions):
  `FUNCNEST`, and "By default, no limit is placed on the number of
  recursive calls."
