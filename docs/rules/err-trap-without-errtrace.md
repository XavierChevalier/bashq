[Documentation](../README.md) › [Rules](README.md) › `err-trap-without-errtrace`

# err-trap-without-errtrace

| Reports | Default |
| --- | --- |
| trap … ERR without set -E: it does not fire in functions | on |

A script sets an ERR trap and never turns on `errtrace` (`set -E`). Without
it, bash does not pass the ERR trap on to functions, command substitutions
and subshells: it clears the trap when one starts and puts it back when it
returns. A command that fails in there does not run the handler where it
fails:

- under `set -e`, a failure in a function stops the script at once, and
  the handler never runs. A failure in a `( … )` or in a loop at the end
  of a pipe ends the subshell; the handler runs after it, with the line
  and the command of the subshell or of the pipeline, not those of the
  command that failed;
- without `set -e`, the failure is lost, unless it is the last command of
  the function or subshell: then the handler runs once, at the call, with
  the line of the call;
- a failure in a `$( … )` whose status nobody reads, `echo "$(cmd)"` or
  `local v=$(cmd)`, never runs it.

An error handler that logs the failing line or cleans up misses the errors
of every function.

```text
deploy.sh:3:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
```

The first `trap … ERR` of a file that sets a handler is reported (also
`trap … ERR EXIT`, signals in any order, `err` in lower case), when
errtrace is on nowhere: not in the shebang (`#!/bin/bash -eE`,
`#!/usr/bin/env -S bash -Eeuo pipefail`), not in a `set` or `shopt`
anywhere in the file, a function included (`set -E`, `set -Eeuo pipefail`,
`set -o errtrace`, `shopt -s -o errtrace`), not in a file it sources, nor
in a file that sources it.

It is reported only where errtrace changes something:

- the file, a file it sources, or a file that sources it defines a
  function. The handlers do not count: the functions a trap action names
  (`trap 'on_error $LINENO' ERR`, `trap cleanup EXIT`) and those only they
  call. Nor do the functions that set the trap, or call one that does
  (`main() { trap … ERR; … }`): their own commands after it run under the
  trap;
- or the file runs, after the trap is set, a `( … )`, a `<( … )`, a
  compound command in a pipeline (`… | while read -r line; do …; done`),
  or a `$( … )`.

These do not count, errtrace changes nothing for them:

- what runs in a condition (`if`, `while`, `until`, left of `&&` or
  `||`): bash runs no ERR trap there, errtrace or not;
- `x=$(cmd)` and `( cd dir && make )`: one command, or commands joined by
  `&&`, `||` or `|`, whose failure is the status of the assignment or of
  the subshell, which the trap sees on that line;
- a `$( … )` of one command that does not fail: `basename`, `dirname`,
  `pwd`, `echo`, `printf`, `date`, `uname`, `whoami`, `hostname`, `id`,
  `nproc`.

Not reported either: `trap - ERR` and `trap '' ERR`, a trap whose action is
a variable (`trap "$handler" ERR`), a trap set in a subshell, which only
lasts as long as the subshell, and a script whose shebang runs another
shell than bash (sh, ksh, zsh): errtrace is an option of bash.

**Fix it.** Turn errtrace on with the other options. The handler then runs
where the command fails, with its line and its command.

```bash
#!/usr/bin/env bash
set -Eeuo pipefail
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}" >&2' ERR
```
