[Documentation](../../docs/README.md) › [Rules](../README.md) › `functions-per-file`

# functions-per-file

| Reports | Default |
| --- | --- |
| a file defines too many functions | on, max 30 |

## Why is this an issue?

A file that defines more than thirty functions holds several topics: the
reader cannot tell which functions work together, and a script that needs
one of them has to source them all. The rule makes no claim about what
bash does; it bounds a count.

### Noncompliant code example

A library of 31 functions, written by a loop, network and file helpers
mixed:

```console
$ { echo '#!/usr/bin/env bash'; for i in $(seq 16); do echo "net::f$i() { echo $i; }"; done; for i in $(seq 15); do echo "fs::f$i() { echo $i; }"; done; } >lib.sh
$ bashq check --rule functions-per-file lib.sh
lib.sh:1 warning file defines 31 functions (max 30) [functions-per-file]

✗ 1 issue: functions-per-file 1 (1 file, 31 functions)
```

## How to fix it

Group the functions by what they work on, one library per group:
`lib/net.sh`, `lib/fs.sh`.

### Compliant solution

```console
$ mkdir lib
$ grep '^net::' lib.sh >lib/net.sh
$ grep '^fs::' lib.sh >lib/fs.sh
$ bashq check --rule functions-per-file lib/net.sh lib/fs.sh
✓ No issues (2 files, 31 functions)
```

## What bashq reports

A file that defines more functions than the max: 30 pass, 31 are reported.
The finding is on line 1, for the whole file.

```console
$ { echo '#!/usr/bin/env bash'; for i in $(seq 30); do echo "f$i() { echo $i; }"; done; } >at.sh
$ bashq check --rule functions-per-file at.sh
✓ No issues (1 file, 30 functions)
```

Nested functions count: 29 functions, and one that declares another, make
31.

```console
$ { echo '#!/usr/bin/env bash'; for i in $(seq 29); do echo "f$i() { echo $i; }"; done; printf 'outer() {\n  inner() { :; }\n}\n'; } >nested.sh
$ bashq check --rule functions-per-file nested.sh
nested.sh:1 warning file defines 31 functions (max 30) [functions-per-file]

✗ 1 issue: functions-per-file 1 (1 file, 31 functions)
```
