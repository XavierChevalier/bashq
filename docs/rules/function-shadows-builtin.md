[Documentation](../README.md) › [Rules](README.md) › `function-shadows-builtin`

# function-shadows-builtin

| Reports | Default |
| --- | --- |
| a function is named like a builtin or a keyword: test, cd, echo | on |

A function is named like a bash builtin: `test() { … }`, `echo() { … }`,
`read() { … }`. Bash looks a name up among the functions before the
builtins, so from the definition on, every `test -f`, `echo` or `read` runs
the function: in the script, in the libraries it sources, and in the script
that sources it, when the file is a library. Code far from the definition
breaks, and the reader of a call cannot tell which one runs. A function
named like a keyword is the opposite trap: `function time { … }` is
allowed, but a call to `time` always runs the keyword, never the function.

```text
run.sh:12 warning function test replaces the builtin test for the whole script and the libraries it sources: every test call runs the function; rename it, e.g. app::test [function-shadows-builtin]
```

Reported, once per definition, on the whole function:

- a builtin of bash 5.2 (`compgen -b`), the punctuation ones included:
  `.`, `:`, `[`, `cd`, `echo`, `printf`, `read`, `set`, `exit`, `kill`,
  `wait`…
- a reserved word (`compgen -k`): `time`, `coproc`, `select`, `if`… Only
  the `function` keyword defines one; `time() { … }` is a syntax error.

Not reported:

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

**Fix it.** Give the function a name of its own, with the prefix of the
script or the library. To change a builtin on purpose, call it from the
function with `builtin`:

```bash
# Before: every test -f of the script now runs the tests of the project.
test() { go test ./...; }

# After
app::test() { go test ./...; }
cd() { builtin cd "$@" && ls; }   # a wrapper, on purpose
```
