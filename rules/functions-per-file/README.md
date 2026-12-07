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

`lib.sh`, a library of 31 functions, network and file helpers mixed:

```bash
#!/usr/bin/env bash
net::f1() { echo 1; }
# ... net::f2 to net::f16
fs::f1() { echo 1; }
# ... fs::f2 to fs::f15
```

```text
lib.sh:1 warning file defines 31 functions (max 30) [functions-per-file]
```

## How to fix it

Group the functions by what they work on, one library per group:
`lib/net.sh`, `lib/fs.sh`.

### Compliant solution

`lib/net.sh` holds the 16 `net::` functions and `lib/fs.sh` the 15 `fs::`
ones: neither file goes over 30, and bashq reports nothing.

```bash
#!/usr/bin/env bash
# lib/net.sh
net::f1() { echo 1; }
# ... net::f2 to net::f16
```

## What bashq reports

A file that defines more functions than the max: 30 pass, 31 are reported.
The finding is on line 1, for the whole file.

Nested functions count: 29 functions, and one that declares another, make
31.

```bash
outer() {
  inner() { :; }
}
```
