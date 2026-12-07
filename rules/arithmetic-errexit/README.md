[Documentation](../../docs/README.md) › [Rules](../README.md) › `arithmetic-errexit`

# arithmetic-errexit

| Reports | Default |
| --- | --- |
| (( … )) stops a set -e script when its value is 0 | on, error |

## Why is this an issue?

An arithmetic command, `(( … ))` or `let`, fails when the value of its
expression is 0. A post-increment's value is the old one: `(( i++ ))` when
`i` is 0 is worth 0, so it fails although `i` is now 1. In a script with
`set -e`, that failure stops the script, without a message, typically on
the first iteration of a counter. The severity is `error`.

### Noncompliant code example

`backup.sh`:

```bash
#!/usr/bin/env bash
set -e
count=0
for f in a b; do
  (( count++ ))
  echo "copied ${f}"
done
echo "copied ${count} files"
```

```text
backup.sh:5:3 error this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true [arithmetic-errexit]
```

The script stops at the first `(( count++ ))`, with status 1, before
copying anything.

## How to fix it

Write the assignment, whose status is 0: `i=$((i + 1))`. Or, for a counter
that starts at 0, a pre-increment `(( ++i ))`, whose value is the new one.

### Compliant solution

```bash
#!/usr/bin/env bash
set -e
count=0
for f in a b; do
  count=$((count + 1))
  echo "copied ${f}"
done
echo "copied ${count} files"
```

The script prints `copied a`, `copied b`, `copied 2 files` and exits with
status 0. A pre-increment from 0 succeeds too (`i` becomes 1); it fails
only from -1.

## What bashq reports

In a script with `set -e`, from a top-level `set` or from the shebang, an
arithmetic command written as a statement whose value can be 0:
`(( i++ ))`, `(( n = 0 ))`, `(( total - 1 ))`, `let count--`. Each of them
fails on 0 (status 1), and succeeds otherwise: `(( i++ ))` with `i` at 1
has status 0.

The `-e` of the shebang counts as a `set -e`:

```bash
#!/bin/bash -e
total=1
(( total - 1 ))
echo "carried on"
```

Run as `./shebang.sh`, this script stops at `(( total - 1 ))` with status
1, and bashq reports that line:

```text
shebang.sh:3:1 error this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true [arithmetic-errexit]
```

## What is not reported

- comparisons and logical tests written as statements (`(( i < 5 ))`,
  `(( !done ))`): they are asserts, and stopping the script is what they
  mean;
- pre-increments (`(( ++i ))`), 0 only when `i` was -1;
- a non-zero number (`(( 1 ))`);
- commands in a condition or a list (`(( n = 0 )) || true`,
  `if (( i - 1 ))`), where `set -e` does not stop the script;
- scripts without `set -e`, or that turn it off again (`set +e`).

```bash
#!/usr/bin/env bash
set -e
i=0
(( ++i ))
(( 1 ))
(( i < 5 ))
(( !done ))
(( n = 0 )) || true
if (( i - 1 )); then echo "not 1"; fi
echo "i=${i}"
```

None of these is reported, and the script runs to its end: it prints
`i=1` and exits with status 0. A comparison that is false still stops a
script, as an assert should: `set -e; (( 3 < 2 ))` exits with status 1.

After `set +e`, the failure no longer stops anything:

```bash
#!/usr/bin/env bash
set -e
set +e
i=0
(( i++ ))
echo "i=${i}"
```

bashq does not report this script, which prints `i=1` and exits with
status 0.

## Resources

- [Bash manual: Conditional Constructs (`(( … ))`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs):
  "If the value of the expression is non-zero, the return status is 0;
  otherwise the return status is 1."
- [Bash manual: The Set Builtin (`-e`)](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
- [BashFAQ/105: Why doesn't set -e do what I expected?](https://mywiki.wooledge.org/BashFAQ/105)
