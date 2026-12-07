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

```bash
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

The script prints `serving` and succeeds. When it exits, the second trap
stops the server, but nothing removes the temporary directory: it is still
there, as `tmp.path` says.

## How to fix it

Set one trap, early, that cleans everything the script may have left, and
keep in variables what there is to clean. To replace a handler on purpose,
for one step of the script, say so with a reset first: `trap - ERR`, then
`trap 'echo "deploy failed" >&2' ERR`.

### Compliant solution

```bash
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

The one trap stops the server and removes the directory.

## What bashq reports

A trap is reported when it sets a handler on `EXIT` (or `0`), `ERR`,
`HUP`, `INT`, `QUIT` or `TERM` (in any case; the last four also as
`SIGINT` or by number, `2`) and another trap has set a different handler
on the same signal before it, in the same run. bashq follows the run as
bash does: from the top level of the file into the functions of the file
it calls, in the order they run, not in the order they are written. A
function the file never calls, a library's, is followed on its own. One
finding per trap, on the first signal it replaces:

```text
serve.sh:10:3 warning this trap on EXIT replaces the one at line 5: its handler never runs; set one trap that calls both cleanups [trap-overwritten]
```

A `RETURN` trap is compared only while the function that set the first
one still runs: in the same function, or in a function it calls. Two
functions that each set a `RETURN` trap for their own cleanup do not
replace each other: each handler runs when its function returns. `DEBUG`
is not followed.

In this script, each call of a function prints its work, then its own cleanup:
`first works`, `first cleans`, `second works`, `second cleans`,
`first works`, `first cleans`.

```bash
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

Each of these keeps, restores or never loses the handler that matters.

`reset.sh` drops its `EXIT` handler, then ignores `INT`: the `kill -INT`
does not stop it, and it ends with `INT ignored` and status 0, with no
handler run.

```bash
#!/usr/bin/env bash
trap 'echo "exit handler"' EXIT
trap - EXIT
trap 'echo "int handler"' INT
trap '' INT
kill -INT $$
echo "INT ignored"
```

`chain.sh` runs both handlers at the exit: `stop server`, then
`cleanup`.

```bash
#!/usr/bin/env bash
cleanup() { echo "cleanup"; }
stop_server() { echo "stop server"; }
trap cleanup EXIT
trap 'stop_server; cleanup' EXIT
```

`back.sh` changes the handler for one step, then puts `cleanup` back: it
prints `step`, then `cleanup` at the exit.

```bash
#!/usr/bin/env bash
cleanup() { echo "cleanup"; }
trap cleanup EXIT
trap 'echo "step failed"' EXIT
echo "step"
trap cleanup EXIT
```

`chain-p.sh` reads the handler in force with `trap -p EXIT`, which prints
`trap -- 'echo "first cleanup"' EXIT`, and chains it: at the exit, it
prints `second cleanup`, then `first cleanup`.

```bash
#!/usr/bin/env bash
trap 'echo "first cleanup"' EXIT
trap -p EXIT
old="$(trap -p EXIT)"
old="${old#"trap -- '"}"
old="${old%"' EXIT"}"
trap "echo 'second cleanup'; ${old}" EXIT
```

In `subshell.sh`, each subshell runs its own handler when it ends:
`subshell cleanup`, `substitution cleanup`, `pipeline cleanup` and
`background cleanup` come as each one ends, and `main cleanup` comes last,
after `main goes on`, when the script exits.

```bash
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

`branches.sh serve` sets only the first trap, and prints `stop server` at
the exit.

```bash
#!/usr/bin/env bash
if [[ ${1:-} == serve ]]; then
  trap 'echo "stop server"' EXIT
else
  trap 'echo "remove files"' EXIT
fi
```

`reset-first.sh` resets the `ERR` handler before it sets a new one, which
says the replacement is on purpose: the `false` prints `deploy failed`.

```bash
#!/usr/bin/env bash
trap 'echo "build failed" >&2' ERR
trap - ERR
trap 'echo "deploy failed" >&2' ERR
false
```

## Resources

- [Bash manual: Bourne Shell Builtins, `trap`](https://www.gnu.org/software/bash/manual/bash.html#index-trap)
