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

```bash
#!/usr/bin/env bash
setup() {
  local mode="dev"
  mode="prod"
  echo "mode: ${mode}"
}
setup
```

It prints `mode: prod`: nothing reads `dev`. bashq reports the first
assignment:

```text
setup.sh:3:3 warning the value of mode is overwritten before it is read: remove this assignment [dead-store]
```

## How to fix it

Remove the first assignment, or use the value before replacing it.

### Compliant solution

```bash
#!/usr/bin/env bash
setup() {
  local mode="prod"
  echo "mode: ${mode}"
}
setup
```

The first assignment did nothing: without it, the script prints the same.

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

```bash
#!/usr/bin/env bash
show() { echo "mode: ${mode}"; }
mode="dev"
show
mode="prod"
```

`show` prints `mode: dev`.

A child process reads an exported value:

```bash
#!/usr/bin/env bash
export MODE="dev"
bash -c 'echo "MODE: ${MODE}"'
MODE="prod"
```

The child prints `MODE: dev`.

A new value that expands the variable, or runs a substitution, which
could, reads the first one; so does indirection in between:

```bash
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

It prints `a-b`, `2`, then `seen: dev`: each first value was read.

An append (`x+=v`) reads the first value; an array element keeps the
other elements; after `declare -n`, the assignment goes through the
reference to another variable:

```bash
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

It prints `/usr/bin:/opt/bin`, `c b`, then `target: set`.

Assigning `RANDOM` seeds the generator, `SECONDS` sets the clock, and
`OPTIND` makes `getopts` start over: the assignment does something even
when the value is never read.

```bash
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

The same seed gives the same number, the clock counts from 100, and both
calls of `opts` find the option `v`. Without the `OPTIND=1`, the second
`getopts` finds no option left, and `opt` is `?`. So even overwritten
assignments of these variables are not reported:

```bash
#!/usr/bin/env bash
RANDOM=42
RANDOM=7
SECONDS=0
SECONDS=10
OPTIND=1
OPTIND=1
```

`local out=""` followed by `out=$(cmd)` is not reported: the substitution
could read `out`, and the empty first value is a common style.

```bash
#!/usr/bin/env bash
f() {
  local out=""
  out="$(date)"
  echo "${out}"
}
f
```

## Resources

- [Bash manual: Shell Parameters](https://www.gnu.org/software/bash/manual/bash.html#Shell-Parameters)
  and [Bash Variables](https://www.gnu.org/software/bash/manual/bash.html#Bash-Variables)
  (`RANDOM`, `SECONDS`, `OPTIND`).
