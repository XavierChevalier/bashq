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

<!--
mktemp makes its files here.

```bash run
export TMPDIR="$PWD"
```
-->

```bash file=build.sh
#!/usr/bin/env bash
set -e
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"; exit 0' EXIT
echo "building"
false
echo "built"
```

```console
$ bashq check --rule exit-trap-status build.sh
build.sh:4:24 warning exit 0 in the EXIT trap replaces the script's status: a failed run exits 0; save the status first, rc=$?, and exit "$rc" [exit-trap-status]

✗ 1 issue: exit-trap-status 1 (1 file, 0 functions)
$ bash build.sh && echo "deploying"
building
deploying
```

The build failed, yet the script exits with 0, so `&&` deploys.

## How to fix it

Do not exit in the trap: bash keeps the status. To leave a handler
function early, use `return`. When the trap must exit, save the status
first and exit with it. A script that must succeed whatever happens says
so with a [disable comment](../../docs/disable.md) and its reason.

### Compliant solution

```bash file=build.sh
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

```console
$ bashq check --rule exit-trap-status build.sh
✓ No issues (1 file, 1 function)
$ bash build.sh && echo "deploying"; echo "exit status: $?"
building
exit status: 1
```

## What bashq reports

What a script exits with, by what its EXIT trap does. Each line of
`traps.txt` is a trap set in a `set -e` script that then fails with 3:

```bash file=traps.txt
trap 'rm -f "$lock"' EXIT
trap 'rm -f "$lock"; true' EXIT
trap 'v=$(exit 0)' EXIT
trap 'rm -f "$lock"; false' EXIT
set +e; trap 'rm -f "$lock"; false' EXIT
trap 'rm -f "$lock"; exit' EXIT
cleanup() { rm -f "$lock"; exit; }; trap cleanup EXIT
trap 'rm -f "$lock"; exit 0' EXIT
trap 'rm -f "$lock"; exit "0"' EXIT
trap 'rm -f "$lock"; exit 256' EXIT
cleanup() { rm -f "$lock"; exit 0; }; trap cleanup EXIT
trap 'rm -f "$lock"; exit 1' EXIT
trap 'exit $?' EXIT
trap 'rm -f "$lock"; exit $?' EXIT
trap "rm -f $lock; exit $?" EXIT
trap "rm -f \$lock; exit \$?" EXIT
trap "exit \$?" EXIT
trap 'rc=$?; rm -f "$lock"; exit "$rc"' EXIT
cleanup() { local rc=$?; rm -f "$lock"; exit "$rc"; }; trap cleanup EXIT
cleanup() { rm -f "$lock"; return 0; }; trap cleanup EXIT
cleanup() { rm -f "$lock"; return 1; }; trap cleanup EXIT
set +e; cleanup() { rm -f "$lock"; return 1; }; trap cleanup EXIT
trap 'rm -f "$lock"; (exit 0)' EXIT
trap 'rm -f "$lock"; v=$(exit 0)' EXIT
trap 'rm -f "$lock"; exit 0 | cat' EXIT
trap 'rm -f "$lock"; exit 0 & wait' EXIT
cleanup() { rm -f "$lock"; (( $1 == 0 )) && exit 0; }; trap 'cleanup $?' EXIT
trap 'rm -f "$lock" || exit $?' EXIT
(exit 5) & pid=$!; trap 'wait "$pid"; exit $?' EXIT
```

`run` writes the script around a trap, with `fail` or the command given
as its last command, runs it, and prints the status it exits with and what
bashq says of it:

```console
$ run() {
>   printf '%s\n' '#!/usr/bin/env bash' 'set -e' 'lock="$(mktemp)"' \
>     'fail() { return 3; }' "$1" "${2:-fail} || exit" 'echo "not reached"' >trap.sh
>   bash trap.sh >/dev/null 2>&1
>   local status=$? verdict=silent
>   bashq check --rule exit-trap-status trap.sh >/dev/null || verdict=reported
>   printf '%-3s %-9s %s\n' "$status" "$verdict" "$1"
> }
$ while IFS= read -r trap; do run "$trap"; done <traps.txt
3   silent    trap 'rm -f "$lock"' EXIT
3   silent    trap 'rm -f "$lock"; true' EXIT
3   silent    trap 'v=$(exit 0)' EXIT
1   silent    trap 'rm -f "$lock"; false' EXIT
3   silent    set +e; trap 'rm -f "$lock"; false' EXIT
3   silent    trap 'rm -f "$lock"; exit' EXIT
3   silent    cleanup() { rm -f "$lock"; exit; }; trap cleanup EXIT
0   reported  trap 'rm -f "$lock"; exit 0' EXIT
0   reported  trap 'rm -f "$lock"; exit "0"' EXIT
0   reported  trap 'rm -f "$lock"; exit 256' EXIT
0   reported  cleanup() { rm -f "$lock"; exit 0; }; trap cleanup EXIT
1   silent    trap 'rm -f "$lock"; exit 1' EXIT
3   silent    trap 'exit $?' EXIT
0   reported  trap 'rm -f "$lock"; exit $?' EXIT
0   reported  trap "rm -f $lock; exit $?" EXIT
0   reported  trap "rm -f \$lock; exit \$?" EXIT
3   silent    trap "exit \$?" EXIT
3   silent    trap 'rc=$?; rm -f "$lock"; exit "$rc"' EXIT
3   silent    cleanup() { local rc=$?; rm -f "$lock"; exit "$rc"; }; trap cleanup EXIT
3   silent    cleanup() { rm -f "$lock"; return 0; }; trap cleanup EXIT
1   silent    cleanup() { rm -f "$lock"; return 1; }; trap cleanup EXIT
3   silent    set +e; cleanup() { rm -f "$lock"; return 1; }; trap cleanup EXIT
3   silent    trap 'rm -f "$lock"; (exit 0)' EXIT
3   silent    trap 'rm -f "$lock"; v=$(exit 0)' EXIT
3   silent    trap 'rm -f "$lock"; exit 0 | cat' EXIT
3   silent    trap 'rm -f "$lock"; exit 0 & wait' EXIT
1   silent    cleanup() { rm -f "$lock"; (( $1 == 0 )) && exit 0; }; trap 'cleanup $?' EXIT
3   silent    trap 'rm -f "$lock" || exit $?' EXIT
5   silent    (exit 5) & pid=$!; trap 'wait "$pid"; exit $?' EXIT
```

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

The runs that succeed, with `true` as the last command: `exit 1` fails
them, the saved status keeps their success, and an `exit 0` under a
condition that reads the status exits 0 only then:

```console
$ run "trap 'rm -f \"\$lock\"; exit 1' EXIT" true
1   silent    trap 'rm -f "$lock"; exit 1' EXIT
$ run 'cleanup() { local rc=$?; rm -f "$lock"; exit "$rc"; }; trap cleanup EXIT' true
0   silent    cleanup() { local rc=$?; rm -f "$lock"; exit "$rc"; }; trap cleanup EXIT
$ run 'cleanup() { rm -f "$lock"; (( $1 == 0 )) && exit 0; }; trap '\''cleanup $?'\'' EXIT' true
0   silent    cleanup() { rm -f "$lock"; (( $1 == 0 )) && exit 0; }; trap 'cleanup $?' EXIT
```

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
subshell. Bash refuses `SIGEXIT`: that trap is never set.

```console
$ run "trap 'echo trap ran; exit 0' SIGEXIT || echo refused"
3   silent    trap 'echo trap ran; exit 0' SIGEXIT || echo refused
$ bash trap.sh; echo "exit status: $?"
…trap: SIGEXIT: invalid signal specification
refused
exit status: 3
```

The finding points at the `exit`, in the trap string or in the function;
an exit that several traps run is reported once.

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

The rows of the table above prove the first ones. An `INT` trap that exits
130:

```bash file=int.sh
#!/usr/bin/env bash
trap 'rm -f lock; exit 130' INT
kill -INT $$
```

```console
$ bashq check --rule exit-trap-status int.sh
✓ No issues (1 file, 0 functions)
$ bash int.sh; echo "exit status: $?"
exit status: 130
```

## Resources

- [Bash manual: Bourne Shell Builtins, `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
  and [`exit`](https://www.gnu.org/software/bash/manual/bash.html#index-exit)
- [POSIX: Shell Command Language](https://pubs.opengroup.org/onlinepubs/9699919799/utilities/V3_chap02.html),
  the special built-in `exit`: with no status, in a trap action, it exits
  with the status from before the trap.
