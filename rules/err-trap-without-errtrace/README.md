[Documentation](../../docs/README.md) › [Rules](../README.md) › `err-trap-without-errtrace`

# err-trap-without-errtrace

| Reports | Default |
| --- | --- |
| trap … ERR without set -E: it does not fire in functions | on |

## Why is this an issue?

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

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}" >&2' ERR
deploy() {
  false
  echo "deployed"
}
deploy
```

The script stops at the `false`, with status 1, without a word from the
handler.

## How to fix it

Turn errtrace on with the other options: `set -Eeuo pipefail`, or
`set -o errtrace`. The handler then runs where the command fails, with its
line and its command.

### Compliant solution

```bash
#!/usr/bin/env bash
set -Eeuo pipefail
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}" >&2' ERR
deploy() {
  false
  echo "deployed"
}
deploy
```

The handler now prints `error on line 5: false` before the script stops
with status 1.

### The other cases, with and without errtrace

The scripts below set the same handler on their line 2 (printing on
standard output), and run with or without `bash -e`, then with `-E`
added.

Under `set -e`, a failure in a subshell, or in a loop at the end of a
pipe, runs the handler after the subshell, with its line and command; with
errtrace, at the `false` too. Run with `bash -e`, `subshell.sh` prints
`error on line 6: ( false; echo "after" )` and exits with status 1; with
`bash -eE`, it prints `error on line 4: false` first.

```bash
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
(
  false
  echo "after"
)
```

`pipe.sh`, with `bash -e`, prints `error on line 3: echo x`, the line of
the pipeline, and exits with status 1; with `bash -eE`, it prints
`error on line 4: false` first.

```bash
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
echo x | while read -r line; do
  false
done
```

Without `set -e`, a failure in the middle of a function is lost; the last
command of a function runs the handler once, at the call. `middle.sh`
prints `after` and succeeds; with `bash -E`, it prints
`error on line 4: false` before `after`.

```bash
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
f() {
  false
  echo "after"
}
f
```

`last.sh` prints `before`, then `error on line 7: false`, the line of the
call:

```bash
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
f() {
  echo "before"
  false
}
f
```

A failure in a `$( … )` whose status nobody reads never runs it; with
errtrace, it runs in the substitution, and prints into it. `subst.sh`
prints `[]` twice and succeeds; with `bash -E`, it prints
`[error on line 3: false]` and `[error on line 4: false]`.

```bash
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
echo "[$(false)]"
f() { local v=$(false); echo "[${v}]"; }
f
```

## What bashq reports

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

The trap of each script above, `subshell.sh`, `pipe.sh`, `middle.sh` and
`subst.sh`, is reported:

```text
middle.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
pipe.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
subshell.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
subst.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
```

## What is not reported

These do not count, errtrace changes nothing for them:

- what runs in a condition (`if`, `while`, `until`, left of `&&` or
  `||`): bash runs no ERR trap there, errtrace or not;
- `x=$(cmd)` and `( cd dir && make )`: one command, or commands joined by
  `&&`, `||` or `|`, whose failure is the status of the assignment or of
  the subshell, which the trap sees on that line;
- a `$( … )` of one command that does not fail: `basename`, `dirname`,
  `pwd`, `echo`, `printf`, `date`, `uname`, `whoami`, `hostname`, `id`,
  `nproc`.

With `bash -E`, `cond.sh` prints only `end`: none of its conditions runs
the handler.

```bash
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
if false; then :; fi
false || true
while false; do :; done
echo "end"
```

`one.sh` is not reported: the handler sees each failure on its own line,
`error on line 3: x=$(false)` and
`error on line 4: ( cd /nonexistent 2> /dev/null && make )`.

```bash
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
x=$(false)
( cd /nonexistent 2>/dev/null && make )
base=$(basename "$0")
```

Not reported either: `trap - ERR` and `trap '' ERR`, a trap whose action is
a variable (`trap "$handler" ERR`), a trap set in a subshell, which only
lasts as long as the subshell, and a script whose shebang runs another
shell than bash (sh, ksh, zsh): errtrace is an option of bash. dash, the
`sh` of Debian and Ubuntu, has neither the ERR trap nor errtrace: it
refuses `trap 'echo failed' ERR`, and `set -o errtrace`. This script is
not reported:

```bash
#!/bin/sh
trap 'echo failed' ERR
f() { false; }
f
```

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-E`, "If set, any trap on ERR is inherited by shell functions, command
  substitutions, and commands executed in a subshell environment."
- [Bash manual: Bourne Shell Builtins, `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
