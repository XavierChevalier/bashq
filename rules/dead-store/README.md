[Documentation](../../docs/README.md) › [Rules](../README.md) › `dead-store`

# dead-store

| Reports | Default |
| --- | --- |
| a value is assigned, then overwritten before it is read | on |

## Why is this an issue?

A variable is assigned, then assigned again before anything can read the
first value: the first assignment does nothing. Either it is a leftover
that misleads the reader, who takes it for the value in use, or the code
meant to read it in between and forgot, which is a bug.

### Noncompliant code example

```bash file=setup.sh
#!/usr/bin/env bash
setup() {
  local mode="dev"
  mode="prod"
  echo "mode: ${mode}"
}
setup
```

```console
$ bashq check --rule dead-store setup.sh
setup.sh:3:3 warning the value of mode is overwritten before it is read: remove this assignment [dead-store]

✗ 1 issue: dead-store 1 (1 file, 1 function)
$ bash setup.sh
mode: prod
```

## How to fix it

Remove the first assignment, or use the value before replacing it.

### Compliant solution

```bash file=setup.sh
#!/usr/bin/env bash
setup() {
  local mode="prod"
  echo "mode: ${mode}"
}
setup
```

The first assignment did nothing: without it, the script prints the same.

```console
$ bashq check --rule dead-store setup.sh
✓ No issues (1 file, 1 function)
$ bash setup.sh
mode: prod
```

## What bashq reports

Bash variables are dynamic: a function, or a child process when the
variable is exported, can read a value without naming it in the code. So
the rule only reports what is certain: the second assignment follows the
first in the same block, with only assignments of other variables in
between, and neither their values nor the new one expands the variable,
uses indirection (`${!name}`) or runs code (`$( … )`, `<( … )`), which
could read it. Plain assignments count, `x=v` and `local x=v` (also
`declare`, `typeset`).

## What is not reported

Each of these reads the first value, or makes the assignment do
something. A function called in between reads it without naming it at
the call:

```bash file=function.sh
#!/usr/bin/env bash
show() { echo "mode: ${mode}"; }
mode="dev"
show
mode="prod"
```

```console
$ bashq check --rule dead-store function.sh
✓ No issues (1 file, 1 function)
$ bash function.sh
mode: dev
```

A child process reads an exported value:

```bash file=export.sh
#!/usr/bin/env bash
export MODE="dev"
bash -c 'echo "MODE: ${MODE}"'
MODE="prod"
```

```console
$ bashq check --rule dead-store export.sh
✓ No issues (1 file, 0 functions)
$ bash export.sh
MODE: dev
```

A new value that expands the variable, or runs a substitution, which
could, reads the first one; so does indirection in between:

```bash file=reads.sh
#!/usr/bin/env bash
out="a"
out="$(echo "${out}-b")"
echo "${out}"
n=1
n=$(( n + 1 ))
echo "${n}"
mode="dev"
name=mode
seen="${!name}"
mode="prod"
echo "seen: ${seen}"
```

```console
$ bashq check --rule dead-store reads.sh
✓ No issues (1 file, 0 functions)
$ bash reads.sh
a-b
2
seen: dev
```

An append (`x+=v`) reads the first value; an array element keeps the
other elements; after `declare -n`, the assignment goes through the
reference to another variable:

```bash file=kinds.sh
#!/usr/bin/env bash
path="/usr/bin"
path+=":/opt/bin"
echo "${path}"
list=(a b)
list[0]=c
echo "${list[@]}"
declare -n ref=target
ref="set"
echo "target: ${target}"
```

```console
$ bashq check --rule dead-store kinds.sh
✓ No issues (1 file, 0 functions)
$ bash kinds.sh
/usr/bin:/opt/bin
c b
target: set
```

Assigning `RANDOM` seeds the generator, `SECONDS` sets the clock, and
`OPTIND` makes `getopts` start over: the assignment does something even
when the value is never read.

```bash file=special.sh
#!/usr/bin/env bash
RANDOM=42
first=$RANDOM
RANDOM=42
again=$RANDOM
[[ ${first} == "${again}" ]] && echo "RANDOM: same number after the same seed"
SECONDS=100
(( SECONDS >= 100 )) && echo "SECONDS: from 100"
opts() { getopts v opt "$@"; echo "OPTIND: ${opt}"; }
opts -v
OPTIND=1
opts -v
```

```bash file=assign.sh
#!/usr/bin/env bash
RANDOM=42
RANDOM=7
SECONDS=0
SECONDS=10
OPTIND=1
OPTIND=1
```

```console
$ bashq check --rule dead-store special.sh assign.sh
✓ No issues (2 files, 1 function)
$ bash special.sh
RANDOM: same number after the same seed
SECONDS: from 100
OPTIND: v
OPTIND: v
```

Without the `OPTIND=1`, the second `getopts` finds no option left:

```console
$ sed -i '/^OPTIND=1$/d' special.sh && bash special.sh | tail -n 1
OPTIND: ?
```

`local out=""` followed by `out=$(cmd)` is not reported: the substitution
could read `out`, and the empty first value is a common style.

```bash file=empty.sh
#!/usr/bin/env bash
f() {
  local out=""
  out="$(date)"
  echo "${out}"
}
f
```

```console
$ bashq check --rule dead-store empty.sh
✓ No issues (1 file, 1 function)
```

## Resources

- [Bash manual: Shell Parameters](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameters)
  and [Bash Variables](https://www.gnu.org/software/bash/manual/bash.html#Bash-Variables)
  (`RANDOM`, `SECONDS`, `OPTIND`).
