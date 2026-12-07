[Documentation](../../docs/README.md) › [Rules](../README.md) › `exit-trap-status`

# exit-trap-status

| Reports | Default |
| --- | --- |
| an EXIT trap exits with a status of its own: the script's failure is lost | on |

## Why is this an issue?

An EXIT trap ends with an `exit` that has a status of its own. When the
trap does not exit, bash ends the script with the status it was exiting
with: under `set -e`, the failed command's. An `exit 0` in the trap
replaces it: `trap 'rm -rf "$tmp"; exit 0' EXIT` turns every failure into
a success, and the CI job that runs the script stays green.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -e
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"; exit 0' EXIT
echo "building"
false
echo "built"
```

The build fails at `false`, yet the script exits with 0, so
`bash build.sh && echo "deploying"` deploys.

## How to fix it

Do not exit in the trap: bash keeps the status. To leave a handler
function early, use `return`. When the trap must exit, save the status
first and exit with it. A script that must succeed whatever happens says
so with a [disable comment](../../docs/disable.md) and its reason.

### Compliant solution

```bash
#!/usr/bin/env bash
set -e
tmp="$(mktemp -d)"
cleanup() {
  local rc=$?
  rm -rf "${tmp}"
  exit "${rc}"
}
trap cleanup EXIT
echo "building"
false
echo "built"
```

The script now exits with the status of the failure, 1, and
`bash build.sh && echo "deploying"` does not deploy.

## What bashq reports

What a script exits with, by what its EXIT trap does, when the trap is
set in a `set -e` script that then fails with 3:

| In the EXIT trap | The script exits with | Reported |
| --- | --- | --- |
| no `exit`: `rm -f "$lock"`, `rm -f "$lock"; true` | 3: bash restores the status after the trap, whatever its last command returned | no |
| a command that fails, `rm -f "$lock"; false` | 1 under `set -e`, which ends the trap with its status; 3 without | no |
| `exit` alone, in the trap or in a function it calls | 3: in an EXIT trap, bash takes the status from before the trap, as POSIX requires | no |
| `exit 0`, `exit "0"`, `exit 256`, in the trap or in a function it calls | 0 | yes |
| `exit 1` | 1, and 1 for a run that succeeded too | no |
| `exit $?` as the first command, `trap 'exit $?' EXIT` or `trap "exit \$?" EXIT` | 3 | no |
| `exit $?` after another command: `rm -f "$lock"; exit $?` | the status of that command: 0 | yes |
| `exit $?` in double quotes: `trap "rm -f $lock; exit $?" EXIT`, or `\$?` after another command | the `$?` of when `trap` ran, expanded then, or of the command before: 0 | yes |
| `rc=$?` or `local rc=$?` first, then `exit "$rc"` | 3 | no |
| `return 0` in the handler function | 3: `return` leaves the function, not the script | no |
| `return 1` in the handler function | 3; under `set -e`, 1: the call of the handler fails, as any command that fails in the trap | no |
| `exit 0` in `( … )`, `$( … )`, a pipeline or `&` | 3: the exit leaves the subshell | no |
| `exit 0` under a condition on the status: `trap 'cleanup $?' EXIT`, then `(( $1 == 0 )) && exit 0` | 1 under `set -e`: the test fails, and so does the call | no |
| `rm -f "$lock" \|\| exit $?` | 3: it only exits when the cleanup fails | no |
| `wait "$pid"; exit $?`, for a job that exits 5 | 5: `wait` hands on the job's status | no |

The runs that succeed, with `true` as the last command: `exit 1` fails
them, with 1; the saved status keeps their success, 0; and an `exit 0`
under a condition that reads the status exits 0 only then.

Reported, in the trap's action and in the functions of the file it calls,
directly or not: the forms that turn a failure into a success.

- `exit 0`, also written `exit "0"` or `exit 256`;
- `exit $?` right after a command whose status has nothing to do with the
  script's: an assignment, `local`, a common command (`rm`, `echo`, `kill`,
  `cd`, `wait` with no job…), or a function of the file that neither reads
  `$?` nor returns a status;
- `exit $?` in a double-quoted trap: bash expands `$?` when `trap` runs,
  not when the trap fires. An escaped `\$?` is read when the trap fires,
  like `$?` in single quotes.

A trap counts when it is on `EXIT` or `0`, alone or with other signals
(`trap '…' INT TERM EXIT`), wherever it is set, in a function or a
subshell. Bash refuses `SIGEXIT`: the `trap` fails with
`trap: SIGEXIT: invalid signal specification`, the trap is never set, and
the script keeps its status.

The finding points at the `exit`, in the trap string or in the function;
an exit that several traps run is reported once:

```text
build.sh:4:24 warning exit 0 in the EXIT trap replaces the script's status: a failed run exits 0; save the status first, rc=$?, and exit "$rc" [exit-trap-status]
```

## What is not reported

- a bare `exit`, a `return`, an exit in a subshell: they keep the status;
- an exit with a variable: `exit "$rc"`, `exit "$status"`;
- an `exit 0` under a condition that reads the status: `$?`, a variable it
  was saved in, or the handler's arguments
  (`trap 'cleanup $?' EXIT`, then `(( $1 == 0 )) && exit 0`);
- an exit with another status, `exit 1`: a failure stays a failure, and it
  is often on purpose, `rm -rf "$tmp" || exit 1`, or a trap that the script
  resets with `trap - EXIT` once it succeeded;
- `exit $?` after a command bashq does not know, such as a function of
  another file, which may return the saved status; after
  `wait "$pid"`, which hands on the job's status; and in
  `rm -rf "$tmp" || exit $?`, which only exits when the cleanup fails;
- traps on other signals: an `INT` or `TERM` trap that exits 130 or 143 is
  right (see [`signal-trap-without-exit`](../signal-trap-without-exit/README.md));
- a trap whose action bashq cannot read: a variable (`trap "$on_exit" EXIT`),
  a function of another file, a `$'…'` string.

The rows of the table above show the first ones. An `INT` trap that exits
130, as this one does, is right:

```bash
#!/usr/bin/env bash
trap 'rm -f lock; exit 130' INT
kill -INT $$
```

## Resources

- [Bash manual: Bourne Shell Builtins, `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
  and [`exit`](https://www.gnu.org/software/bash/manual/bash.html#index-exit)
- [POSIX: Shell Command Language](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html),
  the special built-in `exit`: with no status, in a trap action, it exits
  with the status from before the trap.
