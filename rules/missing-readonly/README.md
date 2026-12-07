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

```bash file=build.sh
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

OUT_DIR=/srv/build
echo "building into ${OUT_DIR}"
```

```console
$ bashq check --rule missing-readonly build.sh
build.sh:6:1 note OUT_DIR is assigned once and never changed: declare it readonly [missing-readonly]

✗ 1 issue: missing-readonly 1 (1 file, 0 functions)
```

A month later, a line further down assigns it again by accident. The
script goes on, and cleans `/`:

```bash file=edited.sh
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

OUT_DIR=/srv/build
OUT_DIR=/  # an accidental change
echo "cleaning ${OUT_DIR}"
```

```console
$ bash edited.sh; echo "exit status: $?"
cleaning /
exit status: 0
```

## How to fix it

Declare it `readonly` where it is assigned: `readonly OUT_DIR=/srv/build`.

### Compliant solution

```bash file=build.sh
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

readonly OUT_DIR=/srv/build
echo "building into ${OUT_DIR}"
```

```console
$ bashq check --rule missing-readonly build.sh
✓ No issues (1 file, 0 functions)
```

The same accidental change now stops the script before it does anything
with the wrong value:

```bash file=edited.sh
#!/usr/bin/env bash
# Builds the app into OUT_DIR.

set -euo pipefail

readonly OUT_DIR=/srv/build
OUT_DIR=/  # an accidental change
echo "cleaning ${OUT_DIR}"
```

```console
$ bash edited.sh; echo "exit status: $?"
…OUT_DIR: readonly variable
exit status: 1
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
below, the script assigns the first column at the top level and runs the
second in a function: bashq says nothing, and bash, once the first
assignment is readonly, refuses the change.

```bash file=changes.txt
X=1|X=2
X=1|X+=2
X=|: "${X:=2}"
X=1|local X=2
X=1|declare X=2
X=1|export X=2
X=1|readonly X=2
X=C|X=fr env
X=1|read -r X <<<2
X=1|mapfile -t X <<<2
X=1|printf -v X '%s' 2
X=1|getopts a X -a
X=1|for X in 2; do :; done
X=1|(( X++ ))
X=1|(( X += 2 ))
X=1|unset X
```

```console
$ while IFS='|' read -r first change; do
>   printf '#!/usr/bin/env bash\n# Changes X.\n%s\nf() {\n  %s\n}\nf\n' "$first" "$change" >changed.sh
>   bashq check --rule missing-readonly changed.sh | grep -q '\[missing-readonly\]' && bashq=reports || bashq=silent
>   bash -c "readonly $first; f() { $change; }; f" 2>&1 | grep -q 'readonly variable' && bash=refuses || bash=accepts
>   echo "$change: bashq $bashq, bash $bash"
> done <changes.txt
X=2: bashq silent, bash refuses
X+=2: bashq silent, bash refuses
: "${X:=2}": bashq silent, bash refuses
local X=2: bashq silent, bash refuses
declare X=2: bashq silent, bash refuses
export X=2: bashq silent, bash refuses
readonly X=2: bashq silent, bash refuses
X=fr env: bashq silent, bash refuses
read -r X <<<2: bashq silent, bash refuses
mapfile -t X <<<2: bashq silent, bash refuses
printf -v X '%s' 2: bashq silent, bash refuses
getopts a X -a: bashq silent, bash refuses
for X in 2; do :; done: bashq silent, bash refuses
(( X++ )): bashq silent, bash refuses
(( X += 2 )): bashq silent, bash refuses
unset X: bashq silent, bash refuses
```

## What is not reported

A value with an expansion (`DIR=$(pwd)`, `LOG="$HOME/log"`): it may
differ from one run to the next, so the name is not a constant of the
code. Nor an assignment inside an `if`, a loop or a function, or of an
array.

```bash file=here.sh
#!/usr/bin/env bash
# Prints where it runs.
DIR=$(pwd)
if [[ -t 1 ]]; then
  COLOR=1
fi
PORTS=(80 443)
echo "${DIR##*/}"
```

```console
$ bashq check --rule missing-readonly here.sh
✓ No issues (1 file, 0 functions)
$ mkdir -p a b && (cd a && bash ../here.sh) && (cd b && bash ../here.sh)
a
b
```

A library (a file without a shebang): the script that sources it may set
the variable first, and sourcing it twice would fail on a readonly
variable.

```bash file=settings.sh
# Settings of the app.
RELEASES=/srv/app
```

```console
$ bashq check --rule missing-readonly settings.sh
✓ No issues (1 file, 0 functions)
$ bash -c 'source ./settings.sh; source ./settings.sh; echo "${RELEASES}"'
/srv/app
$ sed 's/^RELEASES/readonly RELEASES/' settings.sh >readonly-settings.sh
$ bash -c 'source ./readonly-settings.sh; source ./readonly-settings.sh'; echo "exit status: $?"
…RELEASES: readonly variable
exit status: 1
$ bash -c 'readonly RELEASES=/opt/app; source ./readonly-settings.sh'; echo "exit status: $?"
…RELEASES: readonly variable
exit status: 1
```

## Resources

- [Bash manual: `readonly`](https://www.gnu.org/software/bash/manual/bash.html#index-readonly)
- [Google shell style guide](https://google.github.io/styleguide/shellguide.html), naming conventions: constants and environment variables
