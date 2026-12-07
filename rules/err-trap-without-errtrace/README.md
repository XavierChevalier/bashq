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

```bash file=deploy.sh
#!/usr/bin/env bash
set -euo pipefail
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}" >&2' ERR
deploy() {
  false
  echo "deployed"
}
deploy
```

```console
$ bashq check --rule err-trap-without-errtrace deploy.sh
deploy.sh:3:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]

✗ 1 issue: err-trap-without-errtrace 1 (1 file, 1 function)
$ bash deploy.sh; echo "exit status: $?"
exit status: 1
```

The script stops at the `false`, without a word from the handler.

## How to fix it

Turn errtrace on with the other options: `set -Eeuo pipefail`, or
`set -o errtrace`. The handler then runs where the command fails, with its
line and its command.

### Compliant solution

```bash file=deploy.sh
#!/usr/bin/env bash
set -Eeuo pipefail
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}" >&2' ERR
deploy() {
  false
  echo "deployed"
}
deploy
```

```console
$ bashq check --rule err-trap-without-errtrace deploy.sh
✓ No issues (1 file, 1 function)
$ bash deploy.sh; echo "exit status: $?"
error on line 5: false
exit status: 1
```

### The other cases, with and without errtrace

The scripts below set the same handler on their line 2 (printing on
standard output), and run with or without `bash -e`, then with `-E`
added.

Under `set -e`, a failure in a subshell, or in a loop at the end of a
pipe, runs the handler after the subshell, with its line and command; with
errtrace, at the `false` too:

```bash file=subshell.sh
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
(
  false
  echo "after"
)
```

```bash file=pipe.sh
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
echo x | while read -r line; do
  false
done
```

```console
$ bash -e subshell.sh; echo "exit status: $?"
error on line 6: ( false; echo "after" )
exit status: 1
$ bash -eE subshell.sh
error on line 4: false
error on line 6: ( false; echo "after" )
$ bash -e pipe.sh; echo "exit status: $?"
error on line 3: echo x
exit status: 1
$ bash -eE pipe.sh
error on line 4: false
error on line 3: echo x
```

Without `set -e`, a failure in the middle of a function is lost; the last
command of a function runs the handler once, at the call:

```bash file=middle.sh
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
f() {
  false
  echo "after"
}
f
```

```bash file=last.sh
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
f() {
  echo "before"
  false
}
f
```

```console
$ bash middle.sh; echo "exit status: $?"
after
exit status: 0
$ bash -E middle.sh
error on line 4: false
after
$ bash last.sh
before
error on line 7: false
```

A failure in a `$( … )` whose status nobody reads never runs it; with
errtrace, it runs in the substitution, and prints into it:

```bash file=subst.sh
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
echo "[$(false)]"
f() { local v=$(false); echo "[${v}]"; }
f
```

```console
$ bash subst.sh; echo "exit status: $?"
[]
[]
exit status: 0
$ bash -E subst.sh
[error on line 3: false]
[error on line 4: false]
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

```console
$ bashq check --rule err-trap-without-errtrace subshell.sh pipe.sh middle.sh subst.sh
middle.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
pipe.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
subshell.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]
subst.sh:2:1 warning trap … ERR without set -E does not fire inside functions, $( … ) or subshells: their errors skip the handler; add set -E (set -o errtrace) [err-trap-without-errtrace]

✗ 4 issues: err-trap-without-errtrace 4 (4 files, 2 functions)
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

```bash file=cond.sh
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
if false; then :; fi
false || true
while false; do :; done
echo "end"
```

```bash file=one.sh
#!/usr/bin/env bash
trap 'echo "error on line ${LINENO}: ${BASH_COMMAND}"' ERR
x=$(false)
( cd /nonexistent 2>/dev/null && make )
base=$(basename "$0")
```

```console
$ bashq check --rule err-trap-without-errtrace one.sh
✓ No issues (1 file, 0 functions)
$ bash -E cond.sh
end
$ bash one.sh
error on line 3: x=$(false)
error on line 4: ( cd /nonexistent 2> /dev/null && make )
```

Not reported either: `trap - ERR` and `trap '' ERR`, a trap whose action is
a variable (`trap "$handler" ERR`), a trap set in a subshell, which only
lasts as long as the subshell, and a script whose shebang runs another
shell than bash (sh, ksh, zsh): errtrace is an option of bash. dash, the
`sh` of Debian and Ubuntu, has neither the ERR trap nor errtrace:

```bash file=sh.sh
#!/bin/sh
trap 'echo failed' ERR
f() { false; }
f
```

```console requires=dash
$ bashq check --rule err-trap-without-errtrace sh.sh
✓ No issues (1 file, 1 function)
$ dash -c "trap 'echo failed' ERR" 2>/dev/null; echo "exit status: $?"
exit status: 1
$ dash -c 'set -o errtrace' 2>/dev/null; echo "exit status: $?"
exit status: 2
```

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin):
  `-E`, "If set, any trap on ERR is inherited by shell functions, command
  substitutions, and commands executed in a subshell environment."
- [Bash manual: Bourne Shell Builtins, `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
