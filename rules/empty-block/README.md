[Documentation](../../docs/README.md) › [Rules](../README.md) › `empty-block`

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

```bash
#!/usr/bin/env bash
if [[ -f "$1" ]]; then :; else
  echo "missing: $1" >&2
  exit 1
fi
echo "found: $1"
```

On a file that exists, it prints `found: …` and exits with status 0; on
one that does not, it prints `missing: …` and exits with status 1. bashq
reports the empty `then`:

```text
check.sh:2:19 warning then does nothing: remove it, or invert the condition [empty-block]
```

## How to fix it

For `if a; then :; else b; fi`, write `if ! a; then b; fi`. Remove an
empty `else` or last `case` branch.

### Compliant solution

```bash
#!/usr/bin/env bash
if [[ ! -f "$1" ]]; then
  echo "missing: $1" >&2
  exit 1
fi
echo "found: $1"
```

The inverted condition does what the empty `then` did: same output, same
status.

Removing an empty `else` or last `case` branch changes nothing, the
status included: an `if` that runs no branch, and a `case` that matches
no pattern, both have the status 0, as with the empty branch.

## What bashq reports

A `then`, `elif … then`, `else`, a loop body, or the last branch of a
`case` that holds only `:` or `true`:

```bash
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

```text
all.sh:4:21 warning then does nothing: remove it, or invert the condition [empty-block]
all.sh:6:1 warning else does nothing: remove it [empty-block]
all.sh:9:1 warning loop body does nothing: remove the loop, or say in a comment that it waits on its condition [empty-block]
all.sh:12:3 warning case branch does nothing: remove it [empty-block]
```

## What is not reported

An empty `case` branch other than the last one: it keeps its values out of
the branches after it (`-v) ;;` before `*) usage ;;`).

```bash
#!/usr/bin/env bash
case "$1" in
  -v) ;;
  *) echo "usage: options.sh [-v]" >&2; exit 2 ;;
esac
echo "ok"
```

`options.sh -v` prints `ok`. Without the empty branch, `-v` falls into the
usage, and the script exits with status 2.

A comment in the block says the emptiness is deliberate:

```bash
#!/usr/bin/env bash
lock=/tmp/lock
if [[ -f $lock ]]; then
  : # another run holds the lock: nothing to do
fi
```

## Resources

- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs):
  the status of an `if` that runs no branch, and of a `case` that matches
  no pattern, is 0.
