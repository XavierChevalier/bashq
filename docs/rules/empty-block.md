[Documentation](../README.md) › [Rules](README.md) › `empty-block`

# empty-block

| Reports | Default |
| --- | --- |
| a then, else, loop body or case branch does nothing | on |

## Why is this an issue?

A block that holds only `:` or `true` does nothing. `if a; then :; else
b; fi` makes the reader skip a branch to find the one that acts, and read
the condition backwards; an empty `else` or last `case` branch is noise; an
empty loop body runs the loop for nothing. Often it is code that was
removed, or never written.

### Noncompliant code example

<!--
```bash run
touch present
```
-->

```bash file=check.sh
#!/usr/bin/env bash
if [[ -f "$1" ]]; then :; else
  echo "missing: $1" >&2
  exit 1
fi
echo "found: $1"
```

```console
$ bashq check --rule empty-block check.sh
check.sh:2:19 warning then does nothing: remove it, or invert the condition [empty-block]

✗ 1 issue: empty-block 1 (1 file, 0 functions)
$ bash check.sh present; echo "exit status: $?"
found: present
exit status: 0
$ bash check.sh absent; echo "exit status: $?"
missing: absent
exit status: 1
```

## How to fix it

For `if a; then :; else b; fi`, write `if ! a; then b; fi`. Remove an
empty `else` or last `case` branch.

### Compliant solution

```bash file=check.sh
#!/usr/bin/env bash
if [[ ! -f "$1" ]]; then
  echo "missing: $1" >&2
  exit 1
fi
echo "found: $1"
```

The inverted condition does what the empty `then` did:

```console
$ bashq check --rule empty-block check.sh
✓ No issues (1 file, 0 functions)
$ bash check.sh present; echo "exit status: $?"
found: present
exit status: 0
$ bash check.sh absent; echo "exit status: $?"
missing: absent
exit status: 1
```

Removing an empty `else` or last `case` branch changes nothing, the
status included:

```console
$ bash -c 'if false; then echo then; else :; fi; echo "if: $?"; case x in a) echo a ;; *) ;; esac; echo "case: $?"'
if: 0
case: 0
$ bash -c 'if false; then echo then; fi; echo "if: $?"; case x in a) echo a ;; esac; echo "case: $?"'
if: 0
case: 0
```

## What bashq reports

A `then`, `elif … then`, `else`, a loop body, or the last branch of a
`case` that holds only `:` or `true`:

```bash file=all.sh
#!/usr/bin/env bash
if [[ $1 == a ]]; then
  echo a
elif [[ $1 == b ]]; then
  :
else
  true
fi
for f in *; do :; done
case "$1" in
  a) echo a ;;
  *) ;;
esac
```

```console
$ bashq check --rule empty-block all.sh
all.sh:4:21 warning then does nothing: remove it, or invert the condition [empty-block]
all.sh:6:1 warning else does nothing: remove it, or invert the condition [empty-block]
all.sh:9:1 warning loop body does nothing: remove it, or invert the condition [empty-block]
all.sh:12:3 warning case branch does nothing: remove it, or invert the condition [empty-block]

✗ 4 issues: empty-block 4 (1 file, 0 functions)
```

## What is not reported

An empty `case` branch other than the last one: it keeps its values out of
the branches after it (`-v) ;;` before `*) usage ;;`).

```bash file=options.sh
#!/usr/bin/env bash
case "$1" in
  -v) ;;
  *) echo "usage: options.sh [-v]" >&2; exit 2 ;;
esac
echo "ok"
```

```console
$ bashq check --rule empty-block options.sh
✓ No issues (1 file, 0 functions)
$ bash options.sh -v; echo "exit status: $?"
ok
exit status: 0
```

Without the empty branch, `-v` falls into the usage:

```console
$ sed -i '/^  -v) ;;$/d' options.sh && bash options.sh -v; echo "exit status: $?"
usage: options.sh [-v]
exit status: 2
```

A comment in the block says the emptiness is deliberate:

```bash file=lock.sh
#!/usr/bin/env bash
lock=/tmp/lock
if [[ -f $lock ]]; then
  : # another run holds the lock: nothing to do
fi
```

```console
$ bashq check --rule empty-block lock.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs):
  the status of an `if` that runs no branch, and of a `case` that matches
  no pattern, is 0.
