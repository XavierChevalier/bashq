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

```bash
#!/usr/bin/env bash
# Prints the target directory of the backup.
export TARGET="/srv/backup"
x="${1:-/tmp}"
TARGET="${TARGET}"
declare -p TARGET
x=$x
declare -p x
```

`TARGET` stays exported with its value, and `x` keeps its value, spaces
included: the two lines do nothing.

```text
backup.sh:5:1 warning TARGET is assigned its own value: the line does nothing [self-assignment]
backup.sh:7:1 warning x is assigned its own value: the line does nothing [self-assignment]
```

## How to fix it

Delete the line, or assign what was meant. To make an unset variable set
and empty on purpose, say so with `x=${x-}`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Prints the target directory of the backup.
export TARGET="/srv/backup"
x="${1:-/tmp}"
declare -p TARGET
declare -p x
```

The script prints the same, value and attributes.

The attributes of an integer or of an array survive the line too: after
`n=$n` and `a=$a`, `n` is still an integer and `a` still an array with all
its elements.

An unset variable becomes set and empty; under `set -u`, the line stops
the script with an "unbound variable" error.

## What bashq reports

A plain assignment whose value is only the variable itself: `x=$x`,
`x=${x}`, `x="$x"`, `x="${x}"`.

## What is not reported

`local x=$x`, which copies the value into a new scope: the function changes
its own `x`, not the caller's.

```bash
f() {
  local x=$x
  x=inner
}
```

`export X=$X`, which exports the value to the commands the script runs: a
child bash sees `X` only after the `export`.

```bash
export X=$X
```

`x=${x:-default}` and any other expansion with an operator, and `x+=$x`:
they change the value. An empty `x` becomes `default`, and `y=ab` becomes
`abab`.

```bash
x=${x:-default}
y+=$y
```

## Resources

- [Bash manual: Shell Parameters](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameters)
- [Bash manual: The Set Builtin (`-u`)](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
