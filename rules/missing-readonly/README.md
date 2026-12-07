[Documentation](../../docs/README.md) › [Rules](../README.md) › `missing-readonly`

# missing-readonly

| Reports | Default |
| --- | --- |
| a global assigned once and never changed is not readonly | on, note |

## Why is this an issue?

A global of a script is assigned once, at the top level, to a fixed value,
and nothing in the file ever changes it: a constant that does not say so.
Nothing stops a later edit from assigning it again by accident, and bash
goes on with the new value without a word. `readonly` makes the intent
plain and turns that change into an error.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

OUT_DIR=/srv/build
echo "building into ${OUT_DIR}"
```

bashq reports it, here in `build.sh`:

```text
build.sh:6:1 note OUT_DIR is assigned once and never changed: declare it readonly [missing-readonly]
```

A month later, a line further down assigns it again by accident:

```bash
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

OUT_DIR=/srv/build
OUT_DIR=/  # an accidental change
echo "cleaning ${OUT_DIR}"
```

The script goes on with the new value, prints `cleaning /`, and exits
with status 0.

## How to fix it

Declare it `readonly` where it is assigned: `readonly OUT_DIR=/srv/build`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

readonly OUT_DIR=/srv/build
echo "building into ${OUT_DIR}"
```

The same accidental change now stops the script before it does anything
with the wrong value: bash says `OUT_DIR: readonly variable`, prints
nothing, and exits with status 1.

```bash
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

readonly OUT_DIR=/srv/build
OUT_DIR=/  # an accidental change
echo "cleaning ${OUT_DIR}"
```

## What bashq reports

A global of a script (a file with a shebang) assigned at the top level,
outside any `if`, loop or function, to a value with no expansion, and that
the file, functions included, never changes. The variable counts as
changed when the file assigns it again (`=`, `+=`, `${X:=…}`), declares it
(`local`, `declare`, `export`, `readonly`), uses it as the prefix of a
command (`LANG=C sort`), reads into it (`read`, `mapfile`, `printf -v`,
`getopts`), loops over it, changes it in arithmetic (`(( X++ ))`), or
unsets it.

Each of these is a change bash refuses once the variable is readonly, so
such a variable could not be made readonly. For each line of the table
below, a script that assigns the first column at the top level and runs
the second in a function is not reported, and bash, once the first
assignment is readonly, refuses the change: its error says `readonly variable`.

| Top level | In a function |
| --- | --- |
| `X=1` | `X=2` |
| `X=1` | `X+=2` |
| `X=` | `: "${X:=2}"` |
| `X=1` | `local X=2` |
| `X=1` | `declare X=2` |
| `X=1` | `export X=2` |
| `X=1` | `readonly X=2` |
| `X=C` | `X=fr env` |
| `X=1` | `read -r X <<<2` |
| `X=1` | `mapfile -t X <<<2` |
| `X=1` | `printf -v X '%s' 2` |
| `X=1` | `getopts a X -a` |
| `X=1` | `for X in 2; do :; done` |
| `X=1` | `(( X++ ))` |
| `X=1` | `(( X += 2 ))` |
| `X=1` | `unset X` |

## What is not reported

A value with an expansion (`DIR=$(pwd)`, `LOG="$HOME/log"`): it may
differ from one run to the next, so the name is not a constant of the
code. Nor an assignment inside an `if`, a loop or a function, or of an
array. bashq reports nothing in the script below, which prints `a` when
run from a directory `a` and `b` from a directory `b`:

```bash
#!/usr/bin/env bash
# Prints where it runs.
DIR=$(pwd)
if [[ -t 1 ]]; then
  COLOR=1
fi
PORTS=(80 443)
echo "${DIR##*/}"
```

A library (a file without a shebang): the script that sources it may set
the variable first, and sourcing it twice would fail on a readonly
variable.

```bash
# Settings of the app.
RELEASES=/srv/app
```

As it is, the library can be sourced twice. With `readonly RELEASES`, the
second `source` fails with `RELEASES: readonly variable` and status 1, and
so does the first one when the script has made `RELEASES` readonly before
sourcing it.

## Resources

- [Bash manual: `readonly`](https://www.gnu.org/software/bash/manual/bash.html#index-readonly)
- [Google shell style guide](https://google.github.io/styleguide/shellguide.html), naming conventions: constants and environment variables
