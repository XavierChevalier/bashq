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

```bash file=backup.sh
#!/usr/bin/env bash
set -e
count=0
for f in a b; do
  (( count++ ))
  echo "copied ${f}"
done
echo "copied ${count} files"
```

```console
$ bashq check --rule arithmetic-errexit backup.sh
backup.sh:5:3 error this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true [arithmetic-errexit]

✗ 1 issue: arithmetic-errexit 1 (1 file, 0 functions)
$ bash backup.sh; echo "exit status: $?"
exit status: 1
```

The script stopped at the first `(( count++ ))`, before copying anything.

## How to fix it

Write the assignment, whose status is 0: `i=$((i + 1))`. Or, for a counter
that starts at 0, a pre-increment `(( ++i ))`, whose value is the new one.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
set -e
count=0
for f in a b; do
  count=$((count + 1))
  echo "copied ${f}"
done
echo "copied ${count} files"
```

```console
$ bashq check --rule arithmetic-errexit backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh; echo "exit status: $?"
copied a
copied b
copied 2 files
exit status: 0
```

A pre-increment from 0 succeeds; it fails only from -1:

```console
$ bash -c 'set -e; i=0; (( ++i )); echo "i=$i"'; echo "exit status: $?"
i=1
exit status: 0
$ bash -c 'i=-1; (( ++i ))'; echo "exit status: $?"
exit status: 1
```

## What bashq reports

In a script with `set -e`, from a top-level `set` or from the shebang, an
arithmetic command written as a statement whose value can be 0:
`(( i++ ))`, `(( n = 0 ))`, `(( total - 1 ))`, `let count--`. Each of them
fails on 0, and succeeds otherwise:

```console
$ bash -c 'i=0; (( i++ ))'; echo "exit status: $?"
exit status: 1
$ bash -c '(( n = 0 ))'; echo "exit status: $?"
exit status: 1
$ bash -c 'total=1; (( total - 1 ))'; echo "exit status: $?"
exit status: 1
$ bash -c 'count=0; let count--'; echo "exit status: $?"
exit status: 1
$ bash -c 'i=1; (( i++ ))'; echo "exit status: $?"
exit status: 0
```

The `-e` of the shebang counts as a `set -e`:

```bash file=shebang.sh mode=755
#!/bin/bash -e
total=1
(( total - 1 ))
echo "carried on"
```

```console
$ bashq check --rule arithmetic-errexit shebang.sh
shebang.sh:3:1 error this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true [arithmetic-errexit]

✗ 1 issue: arithmetic-errexit 1 (1 file, 0 functions)
$ ./shebang.sh; echo "exit status: $?"
exit status: 1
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

```bash file=kept.sh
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

```console
$ bashq check --rule arithmetic-errexit kept.sh
✓ No issues (1 file, 0 functions)
$ bash kept.sh; echo "exit status: $?"
i=1
exit status: 0
```

A comparison that is false stops the script, as an assert should:

```console
$ bash -c 'set -e; (( 3 < 2 )); echo "carried on"'; echo "exit status: $?"
exit status: 1
```

After `set +e`, the failure no longer stops anything:

```bash file=off.sh
#!/usr/bin/env bash
set -e
set +e
i=0
(( i++ ))
echo "i=${i}"
```

```console
$ bashq check --rule arithmetic-errexit off.sh
✓ No issues (1 file, 0 functions)
$ bash off.sh; echo "exit status: $?"
i=1
exit status: 0
```

## Resources

- [Bash manual: Conditional Constructs (`(( … ))`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs):
  "If the value of the expression is non-zero, the return status is 0;
  otherwise the return status is 1."
- [Bash manual: The Set Builtin (`-e`)](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
- [BashFAQ/105: Why doesn't set -e do what I expected?](https://mywiki.wooledge.org/BashFAQ/105)
