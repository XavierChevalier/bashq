[Documentation](../../docs/README.md) › [Rules](../README.md) › `redundant-jump`

# redundant-jump

| Reports | Default |
| --- | --- |
| a return or continue that changes nothing | on, note |

## Why is this an issue?

A `return` with no status as the last command of a function returns the
status of the command before it, as reaching the end of the function does.
A `continue` as the last command of a loop body starts the next turn, as
reaching the end of the body does. Both are noise that a reader stops on,
looking for what they change. Severity `note`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
has_config() {
  echo "looking for $1"
  [[ -f "$1" ]]
  return
}
for f in "$@"; do
  has_config "$f" || echo "no $f"
  continue
done
```

Given a file that exists and one that does not, it prints `looking for`
for both and `no` for the second. A `return` with no status returns the
status of the last command, with or without it: `f() { false; return; }`
returns 1, as `f() { false; }` does. bashq reports both jumps:

```text
lib.sh:5:3 note return at the end of a function changes nothing: remove it [redundant-jump]
lib.sh:9:3 note continue at the end of a loop changes nothing: remove it [redundant-jump]
```

## How to fix it

Remove the jump.

### Compliant solution

```bash
#!/usr/bin/env bash
has_config() {
  echo "looking for $1"
  [[ -f "$1" ]]
}
for f in "$@"; do
  has_config "$f" || echo "no $f"
done
```

Removing them changes nothing: the script prints the same lines.

## What bashq reports

A `return` with no status as the last command of a function, and a
`continue` (`continue 1`) as the last command of a loop body.

## What is not reported

A jump that does something: `return 1` changes the status, a `return`
that is not the last command skips the rest, `continue 2` skips the rest of
the outer loop. A function whose only command is `return` is left to
[`empty-function`](../empty-function/README.md).

```bash
#!/usr/bin/env bash
refuse() {
  echo "refused"
  return 1
}
check() {
  [[ -n $1 ]] || return
  echo "$1"
}
noop() {
  return
}
for a in 1 2; do
  for b in x; do
    echo "$a$b"
    continue 2
  done
  echo "end $a"
done
```

`f() { true; return 1; }` returns 1; in `f() { return; echo after; }`,
the `echo` never runs and `f` returns 0; and `other.sh` prints `1x` then
`2x`, never `end`.

Nor is the `return` of a function that a trap runs, directly or through
other functions. There, a `return` with no status gives, in bash 5.2 and
earlier, the status from before the trap, not the status of the last
command (bash 5.3 gives the last command's): removing the `return` can
change the status. In an `EXIT` trap after `true`,
`f() { false; return; }` returns 0 in bash 5.2 and 1 in bash 5.3, while
`g() { false; }` returns 1 in both.

```bash
#!/usr/bin/env bash
remove() {
  rm -f "$1"
  return
}
on_exit() {
  remove "${tmp}"
}
tmp="$(mktemp)"
trap on_exit EXIT
```

## Resources

- [Bash manual: Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins)
  (`return`, `continue`).
