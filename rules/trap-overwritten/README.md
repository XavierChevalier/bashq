[Documentation](../../docs/README.md) › [Rules](../README.md) › `trap-overwritten`

# trap-overwritten

| Reports | Default |
| --- | --- |
| a trap replaces an earlier trap on the same signal: the first never runs | on |

## Why is this an issue?

A `trap` sets the handler of a signal and drops the one it had, without a
word. A script that sets `trap 'rm -rf "${tmp}"' EXIT`, then, in a helper,
`trap 'kill "${server_pid}"' EXIT`, has lost its cleanup: the temporary
directory stays behind, run after run.

### Noncompliant code example

<!--
mktemp makes its directory here; ./server runs until it is stopped (5 s
at most), quietly.

```bash run
export TMPDIR="$PWD"
printf '#!/bin/sh\nexec >/dev/null 2>&1\nsleep 5\n' >server
chmod +x server
```
-->

```bash file=serve.sh
#!/usr/bin/env bash
# Serves a temporary directory.
tmp="$(mktemp -d)"
echo "${tmp}" >tmp.path
trap 'rm -rf "${tmp}"' EXIT

start_server() {
  ./server --dir "${tmp}" &
  server_pid=$!
  trap 'kill "${server_pid}"' EXIT
}

start_server
sleep 0.2 # serves for a while
echo "serving"
```

```console
$ bashq check --rule trap-overwritten serve.sh
serve.sh:10:3 warning this trap on EXIT replaces the one at line 5: its handler never runs; set one trap that calls both cleanups [trap-overwritten]

✗ 1 issue: trap-overwritten 1 (1 file, 1 function)
$ bash serve.sh; echo "exit status: $?"
serving
exit status: 0
$ [[ -d $(<tmp.path) ]] && echo "the temporary directory is still there"
the temporary directory is still there
```

The second trap stopped the server, but nothing removed the directory.

## How to fix it

Set one trap, early, that cleans everything the script may have left, and
keep in variables what there is to clean. To replace a handler on purpose,
for one step of the script, say so with a reset first: `trap - ERR`, then
`trap 'echo "deploy failed" >&2' ERR`.

### Compliant solution

```bash file=serve.sh
#!/usr/bin/env bash
# Serves a temporary directory.
tmp="$(mktemp -d)"
echo "${tmp}" >tmp.path
cleanup() {
  [[ -z "${server_pid:-}" ]] || kill "${server_pid}"
  rm -rf "${tmp}"
}
trap cleanup EXIT

start_server() {
  ./server --dir "${tmp}" &
  server_pid=$!
}

start_server
sleep 0.2 # serves for a while
echo "serving"
```

```console
$ bashq check --rule trap-overwritten serve.sh
✓ No issues (1 file, 2 functions)
$ bash serve.sh; echo "exit status: $?"
serving
exit status: 0
$ [[ -d $(<tmp.path) ]] || echo "the temporary directory is removed"
the temporary directory is removed
```

Both servers were stopped by a trap:

```console requires=pgrep
$ sleep 0.1; pgrep -f -- "--dir $PWD/" >/dev/null || echo "no server left"
no server left
```

## What bashq reports

A trap is reported when it sets a handler on `EXIT` (or `0`), `ERR`,
`HUP`, `INT`, `QUIT` or `TERM` (in any case; the last four also as
`SIGINT` or by number, `2`) and another trap has set a different handler
on the same signal before it, in the same run. bashq follows the run as
bash does: from the top level of the file into the functions of the file
it calls, in the order they run, not in the order they are written. A
function the file never calls, a library's, is followed on its own. One
finding per trap, on the first signal it replaces.

A `RETURN` trap is compared only while the function that set the first
one still runs: in the same function, or in a function it calls. Two
functions that each set a `RETURN` trap for their own cleanup do not
replace each other: each handler runs when its function returns. `DEBUG`
is not followed.

```bash file=return.sh
#!/usr/bin/env bash
first() {
  trap 'echo "first cleans"' RETURN
  echo "first works"
}
second() {
  trap 'echo "second cleans"' RETURN
  echo "second works"
}
first
second
first
```

```console
$ bashq check --rule trap-overwritten return.sh
✓ No issues (1 file, 2 functions)
$ bash return.sh
first works
first cleans
second works
second cleans
first works
first cleans
```

## What is not reported

- a reset or an ignore (`trap - EXIT`, `trap EXIT`, `trap '' INT`), and a
  trap set after one;
- the same handler again, however it is quoted (`'rm -rf "$tmp"'`,
  `"rm -rf ${tmp}"`);
- a handler that holds the other one, as text or through the functions of
  the file it calls: the new one chains the old
  (`trap 'stop_server; cleanup' EXIT` after `trap cleanup EXIT`), or keeps
  part of it once a step is over;
- a handler changed for a while: the trap that changes it, when a later
  trap puts the old handler back, and the trap that puts it back;
- a file that reads the traps in force, `trap -p EXIT` (`trap -p` or `trap`
  alone: every signal), to chain them; a file that defines a function
  named `trap`;
- a handler bashq cannot read: `trap "$cleanup" EXIT`;
- a trap in a subshell, `( … )`, `$( … )`, a pipeline, or a command run in
  the background (`worker &`), against one outside it: the subshell has
  traps of its own, which end with it;
- two traps that do not both run: in two branches of one `if` or `case`,
  on the two sides of `||`, or one in a branch that ends with `exit`,
  `exec`, a function of the file that ends with `exit`, or `return` from
  the function the other one runs in; two calls of one function are not
  compared with each other.

Each of these keeps, restores or never loses the handler that matters:

```bash file=reset.sh
#!/usr/bin/env bash
trap 'echo "exit handler"' EXIT
trap - EXIT
trap 'echo "int handler"' INT
trap '' INT
kill -INT $$
echo "INT ignored"
```

```bash file=chain.sh
#!/usr/bin/env bash
cleanup() { echo "cleanup"; }
stop_server() { echo "stop server"; }
trap cleanup EXIT
trap 'stop_server; cleanup' EXIT
```

```bash file=back.sh
#!/usr/bin/env bash
cleanup() { echo "cleanup"; }
trap cleanup EXIT
trap 'echo "step failed"' EXIT
echo "step"
trap cleanup EXIT
```

```bash file=chain-p.sh
#!/usr/bin/env bash
trap 'echo "first cleanup"' EXIT
trap -p EXIT
old="$(trap -p EXIT)"
old="${old#"trap -- '"}"
old="${old%"' EXIT"}"
trap "echo 'second cleanup'; ${old}" EXIT
```

```bash file=subshell.sh
#!/usr/bin/env bash
trap 'echo "main cleanup"' EXIT
( trap 'echo "subshell cleanup"' EXIT; echo "in subshell" )
out="$(trap 'echo "substitution cleanup"' EXIT; echo "in substitution")"
echo "${out}"
echo x | { trap 'echo "pipeline cleanup"' EXIT; cat >/dev/null; }
{ trap 'echo "background cleanup"' EXIT; } &
wait
echo "main goes on"
```

```bash file=branches.sh
#!/usr/bin/env bash
if [[ ${1:-} == serve ]]; then
  trap 'echo "stop server"' EXIT
else
  trap 'echo "remove files"' EXIT
fi
```

```bash file=reset-first.sh
#!/usr/bin/env bash
trap 'echo "build failed" >&2' ERR
trap - ERR
trap 'echo "deploy failed" >&2' ERR
false
```

```console
$ bashq check --rule trap-overwritten reset.sh chain.sh back.sh chain-p.sh subshell.sh branches.sh reset-first.sh
✓ No issues (7 files, 3 functions)
$ bash reset.sh; echo "exit status: $?"
INT ignored
exit status: 0
$ bash chain.sh
stop server
cleanup
$ bash back.sh
step
cleanup
$ bash chain-p.sh
trap -- 'echo "first cleanup"' EXIT
second cleanup
first cleanup
$ bash subshell.sh
in subshell
subshell cleanup
in substitution
substitution cleanup
pipeline cleanup
background cleanup
main goes on
main cleanup
$ bash branches.sh serve
stop server
$ bash reset-first.sh
deploy failed
```

## Resources

- [Bash manual: Bourne Shell Builtins, `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
