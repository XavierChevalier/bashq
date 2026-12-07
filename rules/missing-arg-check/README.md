[Documentation](../../docs/README.md) › [Rules](../README.md) › `missing-arg-check`

# missing-arg-check

| Reports | Default |
| --- | --- |
| a function reads $1 without checking it was given | on |

## Why is this an issue?

A function reads a positional parameter without checking that the caller
gave it. Called with one argument too few, it goes on with an empty value,
without a word: `rm -rf "$1/"` becomes `rm -rf /`.

### Noncompliant code example

```bash
# Removes a directory and what it holds.
fs::clean() {
  rm -rf "$1/"
}
```

When the caller forgets the argument, `fs::clean` runs `rm -rf /`, and the
script goes on as if nothing happened, with status 0.

## How to fix it

Say that the argument is required, with a message for the caller:
`local dir="${1:?usage: fs::clean <dir>}"`. Or turn on `set -u` in the
script: bash then stops on a missing argument, with an error that names it.

### Compliant solution

```bash
# Removes a directory and what it holds.
fs::clean() {
  local dir="${1:?usage: fs::clean <dir>}"
  rm -rf "${dir}/"
}
```

Called with no argument, it stops before `rm`, with a failure, and bash
says which argument is missing: `1: usage: fs::clean <dir>`.

## What bashq reports

A function that reads `$1`, `$2`… without checking it. One finding per
function, on the first parameter read unchecked. In `lib/copy.sh`:

```bash
# Copies a file.
fs::copy() {
  cp "$1" "$2"
}
```

bashq reports `$1`, not `$2`:

```text
lib/copy.sh:3:7 warning fs::copy reads $1 without checking that it was given: an empty value goes on silently; use ${1:?…}, a default ${1:-…}, or test $# [missing-arg-check]
```

## What is not reported

A parameter that is checked, by:

- an expansion that handles a missing value: `${1:?usage: …}`,
  `${1:-default}`, `${1-…}`, `${1:+…}`, anywhere in the function;
- a test on it: `[[ -z $1 ]]`, `[[ -n $1 ]]`, `[[ $1 ]]`, `[ -n "$1" ]`,
  `[ "$1" = "" ]`, `[ "x$1" = "x" ]`, `[[ $1 == "" ]]`.

Any use of `$#`, or a `shift`, counts as checking them all: the function
looks at how many arguments it has. Each of these checks does see the
missing argument: `required` stops with the error `1: missing`,
`alternative` prints `[]` (`${1:+…}` expands to nothing), and each of the
others prints `[missing]`.

```bash
# Each function says what it sees when its argument is missing.
required() { echo "[${1:?missing}]"; }
default() { echo "[${1:-missing}]"; }
default_if_unset() { echo "[${1-missing}]"; }
alternative() { echo "[${1:+given}]"; }
test_z() { [[ -z $1 ]] && echo "[missing]"; }
test_n() { [[ -n $1 ]] || echo "[missing]"; }
test_bare() { [[ $1 ]] || echo "[missing]"; }
test_single_n() { [ -n "$1" ] || echo "[missing]"; }
test_single_equal() { [ "$1" = "" ] && echo "[missing]"; }
test_x_prefix() { [ "x$1" = "x" ] && echo "[missing]"; }
test_equal_empty() { [[ $1 == "" ]] && echo "[missing]"; }
count() { (($#)) && echo "[$1]" || echo "[missing]"; }
```

A file with `nounset` (`set -u`, or `-u` in the shebang) is not checked:
the shell already stops on a missing argument, with an error that names
it. Run, this script stops at `fs::clean` with `$1: unbound variable` and
status 1, and never prints `went on`:

```bash
#!/usr/bin/env bash
set -u
fs::clean() {
  rm -rf "$1/"
}
rm() { echo "rm $*"; }
fs::clean
echo "went on"
```

## Resources

- [Bash manual: Shell Parameter Expansion](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameter-Expansion):
  `${parameter:?word}`, `${parameter:-word}`.
- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-u`.
