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

```bash file=lib/fs.sh
# Removes a directory and what it holds.
fs::clean() {
  rm -rf "$1/"
}
```

The caller forgets the argument. No `rm` is run here: a function stands in
for it and prints the command it would have run.

```console
$ bashq check --rule missing-arg-check lib/fs.sh
lib/fs.sh:3:11 warning fs::clean reads $1 without checking that it was given: an empty value goes on silently; use ${1:?…}, a default ${1:-…}, or test $# [missing-arg-check]

✗ 1 issue: missing-arg-check 1 (1 file, 1 function)
$ bash -c 'rm() { echo "rm $*"; }; source lib/fs.sh; fs::clean; echo "went on"'; echo "exit status: $?"
rm -rf /
went on
exit status: 0
```

## How to fix it

Say that the argument is required, with a message for the caller:
`local dir="${1:?usage: fs::clean <dir>}"`. Or turn on `set -u` in the
script: bash then stops on a missing argument, with an error that names it.

### Compliant solution

```bash file=lib/fs.sh
# Removes a directory and what it holds.
fs::clean() {
  local dir="${1:?usage: fs::clean <dir>}"
  rm -rf "${dir}/"
}
```

```console
$ bashq check --rule missing-arg-check lib/fs.sh
✓ No issues (1 file, 1 function)
$ bash -c 'rm() { echo "rm $*"; }; source lib/fs.sh; fs::clean; echo "went on"' || echo "failed"
lib/fs.sh: line 3: 1: usage: fs::clean <dir>
failed
```

bash stops before `rm`, with a failure, and says which argument is
missing.

## What bashq reports

A function that reads `$1`, `$2`… without checking it. One finding per
function, on the first parameter read unchecked:

```bash file=lib/copy.sh
# Copies a file.
fs::copy() {
  cp "$1" "$2"
}
```

```console
$ bashq check --rule missing-arg-check lib/copy.sh
lib/copy.sh:3:7 warning fs::copy reads $1 without checking that it was given: an empty value goes on silently; use ${1:?…}, a default ${1:-…}, or test $# [missing-arg-check]

✗ 1 issue: missing-arg-check 1 (1 file, 1 function)
```

## What is not reported

A parameter that is checked, by:

- an expansion that handles a missing value: `${1:?usage: …}`,
  `${1:-default}`, `${1-…}`, `${1:+…}`, anywhere in the function;
- a test on it: `[[ -z $1 ]]`, `[[ -n $1 ]]`, `[[ $1 ]]`, `[ -n "$1" ]`,
  `[ "$1" = "" ]`, `[ "x$1" = "x" ]`, `[[ $1 == "" ]]`.

Any use of `$#`, or a `shift`, counts as checking them all: the function
looks at how many arguments it has. Each of these checks does see the
missing argument (`${1:+…}` by expanding to nothing):

```bash file=checks.sh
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

```console
$ bashq check --rule missing-arg-check checks.sh
✓ No issues (1 file, 12 functions)
$ bash -c 'source checks.sh
> for f in default default_if_unset alternative test_z test_n test_bare \
>   test_single_n test_single_equal test_x_prefix test_equal_empty count; do
>   echo "$f: $("$f")"
> done'
default: [missing]
default_if_unset: [missing]
alternative: []
test_z: [missing]
test_n: [missing]
test_bare: [missing]
test_single_n: [missing]
test_single_equal: [missing]
test_x_prefix: [missing]
test_equal_empty: [missing]
count: [missing]
$ bash -c 'source checks.sh; required; echo "went on"' || echo "failed"
checks.sh: line 2: 1: missing
failed
```

A file with `nounset` (`set -u`, or `-u` in the shebang) is not checked:
the shell already stops on a missing argument, with an error that names
it.

```bash file=nounset.sh
#!/usr/bin/env bash
set -u
fs::clean() {
  rm -rf "$1/"
}
rm() { echo "rm $*"; }
fs::clean
echo "went on"
```

```console
$ bashq check --rule missing-arg-check nounset.sh
✓ No issues (1 file, 2 functions)
$ bash nounset.sh; echo "exit status: $?"
nounset.sh: line 4: $1: unbound variable
exit status: 1
```

## Resources

- [Bash manual: Shell Parameter Expansion](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameter-Expansion):
  `${parameter:?word}`, `${parameter:-word}`.
- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-u`.
