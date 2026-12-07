[Documentation](../README.md) › [Rules](README.md) › `exit-trap-status`

# exit-trap-status

| Reports | Default |
| --- | --- |
| an EXIT trap exits with a status of its own: the script's failure is lost | on |

An EXIT trap ends with an `exit` that has a status of its own. When the
trap does not exit, bash ends the script with the status it was exiting
with: under `set -e`, the failed command's. An `exit 0` in the trap
replaces it: `trap 'rm -rf "$tmp"; exit 0' EXIT` turns every failure into
a success, and the CI job that runs the script stays green.

```text
build.sh:4:24 warning exit 0 in the EXIT trap replaces the script's status: a failed run exits 0; save the status first, rc=$?, and exit "$rc" [exit-trap-status]
```

What the script exits with, measured with bash 5.2 on a script that fails
with 3:

| In the EXIT trap | The script exits with |
| --- | --- |
| no `exit` | 3: bash restores the status after the trap, whatever its last command returned (under `set -e`, a command that fails in the trap ends it with its own status) |
| `exit` alone, in the trap or in a function it calls | 3: in an EXIT trap, bash takes the status from before the trap, as POSIX requires |
| `exit 0` | 0 |
| `exit 1` | 1, and 1 for a run that succeeded too |
| `exit $?` as the first command | 3 |
| `exit $?` after another command: `rm -f "$lock"; exit $?` | the status of that command: 0 |
| `exit $?` in double quotes: `trap "rm -f $lock; exit $?" EXIT` | the `$?` of when `trap` ran, expanded then: 0 |
| `rc=$?` or `local rc=$?` first, then `exit "$rc"` | 3 |
| `return 0` in the handler function | 3: `return` leaves the function, not the script |
| `return 1` in the handler function | 3; under `set -e`, 1: the call of the handler fails, as any command that fails in the trap |
| `exit 0` in `( … )`, `$( … )`, a pipeline or `&` | 3: the exit leaves the subshell |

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
subshell. Bash refuses `SIGEXIT`: that trap is never set. The finding points at the `exit`, in the trap string or in the
function; an exit that several traps run is reported once.

Not reported:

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
  right (see [`signal-trap-without-exit`](signal-trap-without-exit.md));
- a trap whose action bashq cannot read: a variable (`trap "$on_exit" EXIT`),
  a function of another file, a `$'…'` string.

**Fix it.** Do not exit in the trap: bash keeps the status. To leave a
handler function early, use `return`. When the trap must exit, save the
status first and exit with it:

```bash
cleanup() {
  local rc=$?
  rm -rf "${tmp}"
  exit "${rc}"
}
trap cleanup EXIT
```

A script that must succeed whatever happens says so with a
[disable comment](../disable.md) and its reason.
