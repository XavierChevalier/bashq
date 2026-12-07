[Documentation](../../docs/README.md) › [Rules](../README.md) › `self-assignment`

# self-assignment

| Reports | Default |
| --- | --- |
| a variable is assigned its own value | on |

## Why is this an issue?

A variable is assigned its own value: `x=$x`, `x="${x}"`. The line does
nothing to a set variable, neither to its value nor to its attributes: it
was probably meant to assign something else. To an unset variable it does
something nobody reading it expects: the variable becomes set and empty,
or, under `set -u`, the line stops the script.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
# Prints the target directory of the backup.
export TARGET="/srv/backup"
x="${1:-/tmp}"
TARGET="${TARGET}"
declare -p TARGET
x=$x
declare -p x
```

```console
$ bashq check --rule self-assignment backup.sh
backup.sh:5:1 warning TARGET is assigned its own value: the line does nothing [self-assignment]
backup.sh:7:1 warning x is assigned its own value: the line does nothing [self-assignment]

✗ 2 issues: self-assignment 2 (1 file, 0 functions)
$ bash backup.sh '/data  dir'
declare -x TARGET="/srv/backup"
declare -- x="/data  dir"
```

## How to fix it

Delete the line, or assign what was meant. To make an unset variable set
and empty on purpose, say so with `x=${x-}`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Prints the target directory of the backup.
export TARGET="/srv/backup"
x="${1:-/tmp}"
declare -p TARGET
declare -p x
```

The script prints the same, value and attributes:

```console
$ bashq check --rule self-assignment backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh '/data  dir'
declare -x TARGET="/srv/backup"
declare -- x="/data  dir"
```

The attributes of an integer or of an array survive the line too:

```console
$ bash -c 'declare -i n=5; declare -a a=(1 2); n=$n; a=$a; declare -p n a'
declare -i n="5"
declare -a a=([0]="1" [1]="2")
```

An unset variable becomes set and empty; under `set -u`, the line stops
the script:

```console
$ bash -c 'unset x; [[ -v x ]] || echo "unset"; x=$x; [[ -v x ]] && echo "set to \"$x\""'
unset
set to ""
$ bash -c 'set -u; unset x; x=$x; echo "after"' || echo "the script failed"
…x: unbound variable
the script failed
```

## What bashq reports

A plain assignment whose value is only the variable itself: `x=$x`,
`x=${x}`, `x="$x"`, `x="${x}"`.

## What is not reported

`local x=$x`, which copies the value into a new scope: the function changes
its own `x`, not the caller's.

```bash file=local.sh
f() {
  local x=$x
  x=inner
}
```

```console
$ bashq check --rule self-assignment local.sh
✓ No issues (1 file, 1 function)
$ bash -c 'x=outer; f() { local x=$x; echo "$x"; x=inner; }; f; echo "$x"'
outer
outer
```

`export X=$X`, which exports the value to the commands the script runs:

```bash file=export.sh
export X=$X
```

```console
$ bashq check --rule self-assignment export.sh
✓ No issues (1 file, 0 functions)
$ bash -c 'X=value; bash -c "echo \"[\$X]\""; export X=$X; bash -c "echo \"[\$X]\""'
[]
[value]
```

`x=${x:-default}` and any other expansion with an operator, and `x+=$x`:
they change the value.

```bash file=ops.sh
x=${x:-default}
y+=$y
```

```console
$ bashq check --rule self-assignment ops.sh
✓ No issues (1 file, 0 functions)
$ bash -c 'x=""; x=${x:-default}; y=ab; y+=$y; echo "$x $y"'
default abab
```

## Resources

- [Bash manual: Shell Parameters](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameters)
- [Bash manual: The Set Builtin (`-u`)](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
