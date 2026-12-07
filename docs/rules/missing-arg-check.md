[Documentation](../README.md) › [Rules](README.md) › `missing-arg-check`

# missing-arg-check

| Reports | Default |
| --- | --- |
| a function reads $1 without checking it was given | on |

A function reads a positional parameter without checking that the caller
gave it. Called with one argument too few, it goes on with an empty value:
`rm -rf "$1/"` becomes `rm -rf /`.

```text
lib/fs.sh:4:13 warning fs::clean reads $1 without checking that it was given: an empty value goes on silently; use ${1:?…}, a default ${1:-…}, or test $# [missing-arg-check]
```

One finding per function, on the first parameter read unchecked. A
parameter is checked by:

- an expansion that handles a missing value: `${1:?usage: …}`,
  `${1:-default}`, `${1-…}`, `${1:+…}`, anywhere in the function;
- a test on it: `[[ -z $1 ]]`, `[[ -n $1 ]]`, `[[ $1 ]]`, `[ -n "$1" ]`,
  `[ "$1" = "" ]`, `[ "x$1" = "x" ]`, `[[ $1 == "" ]]`.

Any use of `$#`, or a `shift`, counts as checking them all: the function
looks at how many arguments it has. A file with `nounset` (`set -u`, or
`-u` in the shebang) is not checked: the shell already stops on a missing
argument, with an error that names it.

**Fix it.** `local dir="${1:?usage: fs::clean <dir>}"`, or turn on
`set -u` in the script.
