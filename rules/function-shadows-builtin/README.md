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

```bash file=run.sh
#!/usr/bin/env bash
test() { echo "running the tests"; }
if test -f /nonexistent; then
  echo "/nonexistent is a file"
fi
```

The `test -f` runs the function, which succeeds:

```console
$ bashq check --rule function-shadows-builtin run.sh
run.sh:2 warning function test replaces the builtin test for the whole script and the libraries it sources: every test call runs the function; rename it, e.g. app::test [function-shadows-builtin]

✗ 1 issue: function-shadows-builtin 1 (1 file, 1 function)
$ bash run.sh
running the tests
/nonexistent is a file
```

A library the script sources runs it too, and a library that defines one
changes the script that sources it:

```bash file=lib/fs.sh
fs::exists() { [ -e "$1" ]; }
```

```bash file=lib/log.sh
echo() { printf 'log: %s\n' "$*"; }
```

```console
$ bash -c 'source lib/fs.sh; [() { echo "my ["; }; fs::exists /nonexistent && echo "exists"'
my [
exists
$ bash -c 'source lib/log.sh; echo "hello"'
log: hello
```

A function named like a keyword never runs: `time` stays the keyword, and
prints its timings instead. With `()`, the definition is a syntax error:

```console
$ bash -c 'function time { echo "my time"; }; time true' 2>&1 | grep -c '^real'
1
$ bash -c 'time() { echo "my time"; }' 2>/dev/null; echo "exit status: $?"
exit status: 2
```

## How to fix it

Give the function a name of its own, with the prefix of the script or the
library. To change a builtin on purpose, call it from the function with
`builtin`.

### Compliant solution

```bash file=run.sh
#!/usr/bin/env bash
app::test() { echo "running the tests"; }
cd() { builtin cd "$@" && echo "now in ${PWD}"; }   # a wrapper, on purpose
if test -f /nonexistent; then
  echo "/nonexistent is a file"
fi
```

```console
$ bashq check --rule function-shadows-builtin run.sh
✓ No issues (1 file, 2 functions)
$ bash run.sh; echo "exit status: $?"
exit status: 0
```

`builtin cd`, `command cd` and `command -p cd` all call the builtin;
`command -v cd` does not call it:

```console
$ bash -c 'cd() { builtin cd "$@" && echo "now in ${PWD}"; }; cd /'
now in /
$ bash -c 'cd() { command cd "$@" && echo "now in ${PWD}"; }; cd /'
now in /
$ bash -c 'cd() { command -p cd "$@" && echo "now in ${PWD}"; }; cd /'
now in /
$ bash -c 'cd() { echo "called"; }; command -v cd'
cd
```

## What bashq reports

Once per definition, on the whole function:

- a builtin of bash (`compgen -b`), the punctuation ones included:
  `.`, `:`, `[`, `cd`, `echo`, `printf`, `read`, `set`, `exit`, `kill`,
  `wait`…
- a reserved word (`compgen -k`): `time`, `coproc`, `select`, `if`… Only
  the `function` keyword defines one; `time() { … }` is a syntax error.

```bash file=time.sh
function time { echo "my time"; }
```

```console
$ bashq check --rule function-shadows-builtin time.sh
time.sh:1 warning function time is named like the keyword time: a call to time runs the keyword, never the function; rename it, e.g. app::time [function-shadows-builtin]

✗ 1 issue: function-shadows-builtin 1 (1 file, 1 function)
$ for n in . : [ cd echo printf read set exit kill wait; do compgen -b | grep -Fxq -- "$n" && printf '%s ' "$n"; done; echo
. : [ cd echo printf read set exit kill wait
$ for n in time coproc select if; do compgen -k | grep -Fxq -- "$n" && printf '%s ' "$n"; done; echo
time coproc select if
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

```bash file=ok.sh
cd() { command cd "$@" && ls; }
help() { echo "usage: ok.sh <command>"; }
date() { echo 2024-01-01; }
( read() { :; } )
command -v mapfile >/dev/null || mapfile() { :; }
```

```console
$ bashq check --rule function-shadows-builtin ok.sh
✓ No issues (1 file, 5 functions)
```

The interactive ones are builtins too. A function stubs an external
command; a definition in a subshell ends with it; a polyfill is not
defined where bash has the builtin:

```console
$ for n in help history fc bind bg fg logout suspend; do compgen -b | grep -Fxq -- "$n" && printf '%s ' "$n"; done; echo
help history fc bind bg fg logout suspend
$ bash -c 'date() { echo 2024-01-01; }; date'
2024-01-01
$ bash -c '( echo() { printf "mine\n"; }; echo x ); echo y'
mine
y
$ bash -c 'command -v mapfile >/dev/null || mapfile() { :; }; type -t mapfile'
builtin
```

dash, the `/bin/sh` of Debian and Ubuntu, has none of the bash-only
builtins:

```bash file=sh-only.sh
#!/bin/sh
pushd() { cd "$1"; }
```

```console
$ bashq check --rule function-shadows-builtin sh-only.sh
✓ No issues (1 file, 1 function)
```

```console requires=dash
$ for n in builtin caller compgen complete compopt declare dirs disown enable let mapfile popd pushd readarray shopt source typeset; do dash -c "command -v $n" >/dev/null && echo "dash has $n"; done; echo "done"
done
```

## Resources

- [Bash manual: Command Search and Execution](https://www.gnu.org/software/bash/manual/bash.html#Command-Search-and-Execution):
  functions are looked up before builtins
- [Bash manual: Reserved Words](https://www.gnu.org/software/bash/manual/bash.html#Reserved-Words)
- [Bash manual: Bash Builtins](https://www.gnu.org/software/bash/manual/bash.html#Bash-Builtins),
  `builtin` and `command`
