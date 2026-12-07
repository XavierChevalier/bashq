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

<!--
```bash run
touch app.conf
```
-->

```bash file=lib.sh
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

```console
$ bashq check --rule redundant-jump lib.sh
lib.sh:5:3 note return at the end of a function changes nothing: remove it [redundant-jump]
lib.sh:9:3 note continue at the end of a loop changes nothing: remove it [redundant-jump]

✗ 2 issues: redundant-jump 2 (1 file, 1 function)
$ bash lib.sh app.conf missing.conf
looking for app.conf
looking for missing.conf
no missing.conf
```

A `return` with no status returns the status of the last command, with
or without it:

```console
$ bash -c 'f() { false; return; }; f'; echo "exit status: $?"
exit status: 1
$ bash -c 'f() { false; }; f'; echo "exit status: $?"
exit status: 1
```

## How to fix it

Remove the jump.

### Compliant solution

```bash file=lib.sh
#!/usr/bin/env bash
has_config() {
  echo "looking for $1"
  [[ -f "$1" ]]
}
for f in "$@"; do
  has_config "$f" || echo "no $f"
done
```

Removing them changes nothing:

```console
$ bashq check --rule redundant-jump lib.sh
✓ No issues (1 file, 1 function)
$ bash lib.sh app.conf missing.conf
looking for app.conf
looking for missing.conf
no missing.conf
```

## What bashq reports

A `return` with no status as the last command of a function, and a
`continue` (`continue 1`) as the last command of a loop body.

## What is not reported

A jump that does something: `return 1` changes the status, a `return`
that is not the last command skips the rest, `continue 2` skips the rest of
the outer loop. A function whose only command is `return` is left to
[`empty-function`](../empty-function/README.md).

```bash file=other.sh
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

```console
$ bashq check --rule redundant-jump other.sh
✓ No issues (1 file, 3 functions)
$ bash -c 'f() { true; return 1; }; f'; echo "exit status: $?"
exit status: 1
$ bash -c 'f() { return; echo after; }; f'; echo "exit status: $?"
exit status: 0
$ bash other.sh
1x
2x
```

Nor is the `return` of a function that a trap runs, directly or through
other functions. There, a `return` with no status gives, in bash 5.2 and
earlier, the status from before the trap, not the status of the last
command (bash 5.3 gives the last command's): removing the `return` can
change the status. Here `f` ends with `return`, `g` does not; `f`'s status
depends on the version (`…`), `g`'s does not:

```console
$ bash -c 'f() { false; return; }; g() { false; }
> trap '\''f; echo "f: $?"; g; echo "g: $?"'\'' EXIT; true'
f: …
g: 1
```

<!--
The version-dependent part, checked on the bash that runs the page:

```console
$ { f=$(bash -c 'f() { false; return; }; trap '\''f; echo "$?"'\'' EXIT; true')
> if (( BASH_VERSINFO[0] * 100 + BASH_VERSINFO[1] <= 502 )); then want=0; else want=1; fi
> [[ $f == "$want" ]] && echo "f returns the status the prose gives for this bash"; }
f returns the status the prose gives for this bash
```
-->

```bash file=cleanup.sh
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

```console
$ bashq check --rule redundant-jump cleanup.sh
✓ No issues (1 file, 2 functions)
```

## Resources

- [Bash manual: Bourne Shell Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins)
  (`return`, `continue`).
