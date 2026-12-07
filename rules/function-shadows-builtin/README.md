[Documentation](../../docs/README.md) › [Rules](../README.md) › `function-shadows-builtin`

# function-shadows-builtin

| Reports | Default |
| --- | --- |
| a function is named like a builtin or a keyword: test, cd, echo | on |

## Why is this an issue?

A function is named like a bash builtin: `test() { … }`, `echo() { … }`,
`read() { … }`. Bash looks a name up among the functions before the
builtins, so from the definition on, every `test -f`, `echo` or `read` runs
the function: in the script, in the libraries it sources, and in the script
that sources it, when the file is a library. Code far from the definition
breaks, and the reader of a call cannot tell which one runs. A function
named like a keyword is the opposite trap: `function time { … }` is
allowed, but a call to `time` always runs the keyword, never the function.

### Noncompliant code example

```bash
#!/usr/bin/env bash
test() { echo "running the tests"; }
if test -f /nonexistent; then
  echo "/nonexistent is a file"
fi
```

The `test -f` runs the function, which prints `running the tests` and
succeeds: the script then says `/nonexistent is a file`. bashq reports
the definition:

```text
run.sh:2 warning function test replaces the builtin test for the whole script and the libraries it sources: every test call runs the function; rename it, e.g. app::test [function-shadows-builtin]
```

A library the script sources runs it too: with a function `[` defined,
`fs::exists() { [ -e "$1" ]; }` from `lib/fs.sh` calls that function, and
answers that `/nonexistent` exists. And a library that defines one, such
as `echo() { printf 'log: %s\n' "$*"; }` in `lib/log.sh`, changes every
`echo` of the script that sources it: `echo "hello"` prints `log: hello`.

A function named like a keyword never runs: after
`function time { echo "my time"; }`, `time true` is still the keyword, and
prints its timings instead. With `()`, `time() { … }`, the definition is a
syntax error, and bash exits 2.

## How to fix it

Give the function a name of its own, with the prefix of the script or the
library. To change a builtin on purpose, call it from the function with
`builtin`.

### Compliant solution

```bash
#!/usr/bin/env bash
app::test() { echo "running the tests"; }
cd() { builtin cd "$@" && echo "now in ${PWD}"; }   # a wrapper, on purpose
if test -f /nonexistent; then
  echo "/nonexistent is a file"
fi
```

`test -f` is the builtin again: the script prints nothing and exits 0.
`builtin cd`, `command cd` and `command -p cd` all call the builtin, so
`cd /` in the wrapper changes the directory and prints `now in /`;
`command -v cd` does not call it, it only prints `cd`.

## What bashq reports

Once per definition, on the whole function:

- a builtin of bash (`compgen -b`), the punctuation ones included:
  `.`, `:`, `[`, `cd`, `echo`, `printf`, `read`, `set`, `exit`, `kill`,
  `wait`…
- a reserved word (`compgen -k`): `time`, `coproc`, `select`, `if`… Only
  the `function` keyword defines one; `time() { … }` is a syntax error.

```bash
function time { echo "my time"; }
```

```text
time.sh:1 warning function time is named like the keyword time: a call to time runs the keyword, never the function; rename it, e.g. app::time [function-shadows-builtin]
```

## What is not reported

- a wrapper, which calls the builtin it replaces on purpose:
  `builtin cd`, `command cd`, `command -p cd`, or a name bashq cannot read
  (`builtin "${FUNCNAME[0]}"`), anywhere in its body. `command -v cd` does
  not call it.
- the builtins of an interactive shell, which a script never calls: `help`,
  `history`, `fc`, `bind`, `bg`, `fg`, `logout`, `suspend`. `help` is the
  usual name of a script's usage function.
- an external command, `ls`, `curl`, `date`: a function in its place is how
  a test stubs it.
- a definition that runs in a subshell and ends with it: in `( … )`,
  `$( … )`, `<( … )`, a pipeline, a command run with `&` or `coproc`; and
  in a test case, `test_*`, `before_each` or `after_each`, which bashx runs
  in a subshell of its own, where replacing `read` is the point. A heredoc,
  such as the body of a bashx `mock`, is text, not a definition.
- a polyfill: a definition under an `if`, a `case`, or a `&&` / `||` whose
  condition names the function or reads `BASH_VERSINFO` or `BASH_VERSION`:
  `command -v mapfile >/dev/null || mapfile() { … }`,
  `if (( BASH_VERSINFO[0] < 4 )); then readarray() { … }; fi`.
- in a script for another shell (`#!/bin/sh`), the builtins that only bash
  has: `builtin`, `caller`, `compgen`, `complete`, `compopt`, `declare`,
  `dirs`, `disown`, `enable`, `let`, `mapfile`, `popd`, `pushd`,
  `readarray`, `shopt`, `source`, `typeset`. A sh script that defines
  `pushd` adds what dash lacks.

bashq reports none of these definitions:

```bash
cd() { command cd "$@" && ls; }
help() { echo "usage: ok.sh <command>"; }
date() { echo 2024-01-01; }
( read() { :; } )
command -v mapfile >/dev/null || mapfile() { :; }
```

The interactive ones are builtins too, but a script never calls them. The
`date` function stubs the external command; the `read` defined in
`( … )` is gone after it; and the `mapfile` polyfill is not defined where
bash has the builtin, which stays a builtin.

dash, the `/bin/sh` of Debian and Ubuntu, has none of the bash-only
builtins, and bashq does not report this sh script:

```bash
#!/bin/sh
pushd() { cd "$1"; }
```

## Resources

- [Bash manual: Command Search and Execution](https://www.gnu.org/software/bash/manual/bash.html#Command-Search-and-Execution):
  functions are looked up before builtins
- [Bash manual: Reserved Words](https://www.gnu.org/software/bash/manual/bash.html#Reserved-Words)
- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins),
  `builtin` and `command`
