[Documentation](../README.md) › [Rules](README.md) › `trap-overwritten`

# trap-overwritten

| Reports | Default |
| --- | --- |
| a trap replaces an earlier trap on the same signal: the first never runs | on |

A `trap` sets the handler of a signal and drops the one it had. A script
that sets `trap 'rm -rf "${tmp}"' EXIT`, then, in a helper,
`trap 'kill "${server_pid}"' EXIT`, has lost its cleanup without a word:
the temporary directory stays behind, run after run.

```text
serve.sh:10:3 warning this trap on EXIT replaces the one at line 5: its handler never runs; set one trap that calls both cleanups [trap-overwritten]
```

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

Not reported:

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

**Fix it.** Set one trap, early, that cleans everything the script may
have left, and keep in variables what there is to clean:

```bash
tmp="$(mktemp -d)"
cleanup() {
  [[ -z "${server_pid:-}" ]] || kill "${server_pid}"
  rm -rf "${tmp}"
}
trap cleanup EXIT

start_server() {
  ./server --dir "${tmp}" &
  server_pid=$!
}
```

To replace a handler on purpose, for one step of the script, say so with
a reset first: `trap - ERR`, then `trap 'echo "deploy failed" >&2' ERR`.
