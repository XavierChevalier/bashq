[Documentation](../../docs/README.md) › [Rules](../README.md) › `exit-in-subshell`

# exit-in-subshell

| Reports | Default |
| --- | --- |
| exit or return in a pipeline, ( … ) or $( … ) only leaves the subshell | on |

## Why is this an issue?

An `exit` or a `return` runs in a subshell: a stage of a pipeline (the
last one too), `( … )`, `$( … )`, `<( … )`. It only ends that subshell:
the script, or the function, goes on with the next command, and the
status is lost or ignored.

### Noncompliant code example

```bash file=release.sh
#!/usr/bin/env bash
find . -name '*.lock' | while read -r f; do
  echo "locked: $f" >&2
  exit 1
done
echo "make release"
```

A lock file is there, yet the release goes on, and the script exits 0:

```console
$ bashq check --rule exit-in-subshell release.sh
release.sh:4:3 warning exit in a pipeline only ends the subshell of this stage: the script goes on; run the loop in this shell: done < <(…) instead of a pipe [exit-in-subshell]

✗ 1 issue: exit-in-subshell 1 (1 file, 0 functions)
$ touch db.lock; bash release.sh; echo "exit status: $?"
locked: ./db.lock
make release
exit status: 0
```

## How to fix it

Run the loop in the script's shell, fed by a process substitution instead
of a pipe: `exit`, `return` and the variables the loop sets then work.

Group with `{ …; }` when no subshell is needed:
`[[ -f $f ]] || { echo "no $f" >&2; exit 1; }`. Otherwise, test the
status where it lands: `( cd "$dir" && make ) || exit`, `x=$(cmd) || exit`
in an assignment of its own (`local x` first), `cmd | while …; done || exit`
(with `set -o pipefail` for an earlier stage).

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
while read -r f; do
  echo "locked: $f" >&2
  exit 1
done < <(find . -name '*.lock')
echo "make release"
```

```console
$ bashq check --rule exit-in-subshell release.sh
✓ No issues (1 file, 0 functions)
$ bash release.sh; echo "exit status: $?"
locked: ./db.lock
exit status: 1
```

The other fixes exit the script too:

```console
$ bash -c '[[ -f /nonexistent ]] || { echo "no file" >&2; exit 1; }
> echo "next"'; echo "exit status: $?"
no file
exit status: 1
$ bash -c 'x=$(false) || exit 4
> echo "next"'; echo "exit status: $?"
exit status: 4
$ bash -c 'echo x | while read -r l; do exit 5; done || exit
> echo "next"'; echo "exit status: $?"
exit status: 5
```

## What bashq reports

What bash does with the status of the subshell:

| Code | What happens |
| --- | --- |
| `cmd \| while …; do exit 1; done; next` | `next` runs |
| the same, with `set -e` | the pipeline fails: the script stops, with 1 |
| the same, `exit 0` with `set -e` | `next` runs: a status of 0 never stops it |
| the same, with `shopt -s lastpipe` | the last stage runs in the script's shell: `exit` ends the script |
| `{ …; exit 1; } \| tee log` with `set -e` | the script goes on: the status of a pipeline is its last stage's |
| the same, with `set -eo pipefail` | the script stops |
| `f() { cmd \| while …; do return 1; done; next; }` | `next` runs: `f` returns its status |
| the same, `set -e`, `f` called alone | the script stops instead of `f` returning 1 |
| the same, `set -e`, `if f; then` | `set -e` is off in `f`: `next` runs |
| `x=$(cmd \|\| exit 1)` with `set -e` | the assignment fails: the script stops |
| `local x=$(cmd \|\| exit 1)` with `set -e` | `local` returns 0: the script goes on, `x` empty |

Each row, run:

```console
$ bash -c 'set -e
> echo x | while read -r l; do exit 1; done
> echo "next"'; echo "exit status: $?"
exit status: 1
$ bash -c 'set -e
> echo x | while read -r l; do exit 0; done
> echo "next"'; echo "exit status: $?"
next
exit status: 0
$ bash -c 'shopt -s lastpipe
> echo x | while read -r l; do exit 1; done
> echo "next"'; echo "exit status: $?"
exit status: 1
$ bash -c 'set -e
> { echo log; exit 1; } | cat >/dev/null
> echo "next"'; echo "exit status: $?"
next
exit status: 0
$ bash -c 'set -eo pipefail
> { echo log; exit 1; } | cat >/dev/null
> echo "next"'; echo "exit status: $?"
exit status: 1
$ bash -c 'f() {
>   echo x | while read -r l; do return 1; done
>   echo "next"
> }
> f; echo "f: $?"'
next
f: 0
$ bash -c 'set -e
> f() {
>   echo x | while read -r l; do return 1; done
>   echo "next"
> }
> f; echo "after f"'; echo "exit status: $?"
exit status: 1
$ bash -c 'set -e
> f() {
>   echo x | while read -r l; do return 1; done
>   echo "next"
> }
> if f; then echo "f: 0"; fi'
next
f: 0
$ bash -c 'set -e
> x=$(false || exit 1)
> echo "next"'; echo "exit status: $?"
exit status: 1
$ bash -c 'set -e
> f() {
>   local x=$(false || exit 1)
>   echo "next, x=[$x]"
> }
> f'; echo "exit status: $?"
next, x=[]
exit status: 0
```

An `exit` or `return` is reported unless its status gets out of the
subshell and ends the script (`exit`) or the function (`return`) anyway,
or is tested. The status of a subshell is:

| Subshell | Its status becomes the status of |
| --- | --- |
| a stage of a pipeline | the pipeline, for the last stage; for another stage, only under `set -o pipefail`, and not for a 0 |
| `( … )` | the command `( … )` |
| `$( … )` | an assignment with no command, `x=$(…)`; it is lost in `local`, `declare`, `export`, `readonly`, an argument, a `for` list |
| `<( … )`, `>( … )` | nothing: it is lost |

```console
$ bash -c '( echo "no file" >&2; exit 1 ); echo "status: $?"'
no file
status: 1
$ bash -c 'echo "got [$(exit 3)]"; echo "echo: $?"
> for w in $(exit 3); do :; done; echo "for: $?"'
got []
echo: 0
for: 0
$ bash -c 'set -eo pipefail
> cat <(exit 1)
> echo "next"'; echo "exit status: $?"
next
exit status: 0
```

From there, the status ends the script or the function when:

- it is the last thing the script runs (for `exit`), or the function (for
  `return`), through the ends of blocks, of `if` and `case` branches and
  the right of `&&` and `||`, not in a loop. For an `exit` at the end of a
  function, the status becomes the function's: it counts when every call
  of the function in the file does the same (`main "$@"` on the last
  line), or when the file never calls it;
- `set -e` stops on it, for an `exit` with a status that may not be 0:
  `set -e` is on (the shebang, or a `set` anywhere in the file) and not
  ignored where the status lands: not in a condition, left of `&&` or
  `||`, after `!`, nor in a `$( … )` without `shopt -s inherit_errexit`.

It is tested in the condition of an `if`, `while` or `until`, left of
`&&` or `||` (a status of 0 goes on past `||`), after `!`, or when the
next command reads `$?` or `PIPESTATUS`. `set -e` never helps a `return`:
the script stops where the function should have returned, and the
function goes on when it is called in a condition.

## What is not reported

- an `exit` in `( … )`, `$( … )` or `<( … )` that skips the rest of it:
  `( cd "$dir" || exit; make )` is the usual guard, in a subshell written
  on purpose, and does what it says. Only an `exit` with nothing left to
  skip, whose one effect is the status, is checked:
  `[[ -f $f ]] || ( echo "no $f" >&2; exit 1 )`. A stage of a pipeline is
  a subshell nobody wrote, unless it is a `( … )`: every `exit` there is
  checked. A `return` is checked in every subshell, guards and `return 0`
  included: in a function, it reads as leaving the function;
- `exit 0` in `( … )`, `$( … )` or `<( … )`: it ends the subshell early,
  on success. In a stage of a pipeline, it is reported: a loop ends with
  `break`;
- `( exit 3 )` alone, which sets `$?`;
- `return` outside a function: `(return 0 2>/dev/null)` tells whether the
  file is sourced; and in a function whose body is the subshell,
  `f() ( … )`;
- the last stage of a pipeline when `shopt -s lastpipe` is set anywhere in
  the file;
- a subshell in the background, `( … ) &` or `coproc`, whose status
  `wait` reads; an `exit` in a function called from a subshell
  (`cmd | die`), or in a string (`bash -c 'exit 1'`, a heredoc).

```bash file=ok.sh
( cd "$1" || exit; make )
x=$( [[ -f $1 ]] || exit 0; cat "$1" )
( exit 3 )
(return 0 2>/dev/null) && sourced=1
```

```console
$ bashq check --rule exit-in-subshell ok.sh
✓ No issues (1 file, 0 functions)
```

The guard skips the rest of the subshell, and the status of `( … )` is
the status of the command; `( exit 3 )` sets `$?`; `(return 0)` succeeds
only in a sourced file:

```console
$ bash -c '( cd /nonexistent 2>/dev/null || exit; echo "make" ); echo "status: $?"'
status: 1
$ bash -c '( exit 3 ); echo "status: $?"'
status: 3
$ echo 'if (return 0 2>/dev/null); then echo "sourced"; else echo "run"; fi' >sourced.sh
$ bash sourced.sh; bash -c 'source sourced.sh'
run
sourced
```

## Resources

- [Bash manual: Pipelines](https://www.gnu.org/software/bash/manual/bash.html#Pipelines):
  "Each command in a multi-command pipeline … is executed in its own
  subshell", and `lastpipe`
- [Bash manual: Command Execution Environment](https://www.gnu.org/software/bash/manual/bash.html#Command-Execution-Environment)
- [ShellCheck SC2106](https://www.shellcheck.net/wiki/SC2106): this only
  exits the subshell caused by the pipeline
