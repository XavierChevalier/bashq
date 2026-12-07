[Documentation](../../docs/README.md) › [Rules](../README.md) › `signal-trap-without-exit`

# signal-trap-without-exit

| Reports | Default |
| --- | --- |
| an INT or TERM trap does not exit: the script goes on after Ctrl-C | on |

## Why is this an issue?

A trap gives `INT` or `TERM` a handler that does not end the script. Once
a signal has a handler, it no longer kills the script: bash runs the
handler, then goes on with the next command. With `trap cleanup EXIT INT
TERM` and a `cleanup` that only removes files, Ctrl-C, or a CI job
cancelled with `TERM`, removes the temporary files, then the script
carries on without them, runs the cleanup again when it ends, and exits
with status 0.

### Noncompliant code example

The build gets the signal while it runs: here `kill` sends it, as Ctrl-C
or the CI job that cancels it would.

```bash
#!/usr/bin/env bash
# Builds in a work directory; SIGNAL is the signal the build gets.
work="$(mktemp -d)"
cleanup() {
  rm -rf "${work}"; echo "cleaned up"
}
trap cleanup EXIT INT TERM
echo "step 1" >"${work}/log"
kill -"${SIGNAL:-INT}" $$
[[ -d ${work} ]] || echo "step 2 without the work directory"
echo "build done"
```

After `INT`, or `TERM`, the handler removes the work directory and prints
`cleaned up`; then the script goes on to step 2 without its work
directory, prints `build done`, runs the cleanup a second time when it
ends, and exits with status 0.

`set -e` does not save it: it stops the script only when the command the
signal interrupted fails, and a `kill` sent to the script alone interrupts
nothing. `bash -e build.sh` goes on the same way, and exits with status 0.

When the signal does interrupt a command, as `TERM` sent to the script and
to the `sleep` it runs (a CI runner signals the whole process group), the
handler runs, and the script goes on after the `sleep`; under `set -e`, the
`sleep` killed by `TERM` fails with 143, which stops it. (Ctrl-C sends
`INT` to the process group too, but a command run in the background of a
script ignores `INT`, so `TERM` is the signal to send to both here.)

Sent `TERM` during its `sleep`, this script runs the handler, then prints
`build done`, runs the cleanup again at the end, and exits with status 0.
Under `set -e`, it runs the cleanup twice, never prints `build done`, and
exits with 143.

```bash
#!/usr/bin/env bash
cleanup() { echo "cleaned up"; }
trap cleanup EXIT INT TERM
echo started >started
sleep 1
echo "build done"
```

## How to fix it

Trap the cleanup on `EXIT` only: bash runs the `EXIT` trap when `INT`,
`TERM` or `HUP` kills the script, then the script dies of the signal, as
its caller expects. If the signal needs a handler of its own, end it with
the status of a script the signal kills, 128 + its number: `exit 130` for
`INT`, `exit 143` for `TERM`, `exit 129` for `HUP`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Builds in a work directory; SIGNAL is the signal the build gets.
work="$(mktemp -d)"
cleanup() {
  rm -rf "${work}"; echo "cleaned up"
}
trap cleanup EXIT
echo "step 1" >"${work}/log"
kill -"${SIGNAL:-INT}" $$
[[ -d ${work} ]] || echo "step 2 without the work directory"
echo "build done"
```

The cleanup runs once, and the script dies of the signal: status 130 for
`INT`, 143 for `TERM`, 129 for `HUP`. A handler of its own that ends with
`exit 130` does the same. A bare `exit` keeps the status of the last
command before the signal, which can be 0: with
`trap "echo cleaned up; exit" INT`, run after `true`, the script stops
after the cleanup, with status 0.

## What bashq reports

A trap is reported when it names `INT` or `TERM`, in any of the forms bash
accepts (`INT`, `SIGINT`, `int`, `2`; `TERM`, `15`), and bashq can read its
whole handler: a string, parsed as bash, or a function of the file,
followed into the functions of the file it calls. The handler runs at
least one command that changes something (`rm`, `umount`, `docker`…), and
nothing that ends the script. The finding is on the `trap`:

```text
build.sh:7:1 warning the handler of INT does not exit: after Ctrl-C the script goes on; trap the cleanup on EXIT only, or end the handler with exit 130 [signal-trap-without-exit]
```

## What is not reported

- a handler that ends the script, even in an `if`: `exit`, `exec cmd`, or
  `kill`, which re-raises the signal (`trap - INT; kill -INT $$`) or passes
  it on to the processes the script waits for (`kill -TERM "$child"`, as
  in the entrypoint of a container);
- a handler that sets a variable (`stop=1`, `((stop++))`, `declare -g`,
  `printf -v`): the script reads it and stops on its own terms; or that
  runs `return`, `break` or `continue`;
- a handler that only prints (`echo`, `printf`, `:`): nothing is lost when
  the script goes on, and a script may ignore Ctrl-C on purpose during a
  step that must not be cut;
- a handler bashq cannot read: a variable (`trap "$on_int" INT`), a command
  substitution, `eval`, a function the file does not define, or any command
  that could be one (`die`, `log::fatal`): it may exit. Only builtins and
  the common commands of a cleanup count as known;
- `trap '' INT`, which ignores the signal on purpose, and `trap - INT`,
  `trap INT`, `trap 2 15`, which reset it;
- `HUP` alone: a long-running script traps it to reload its settings and
  go on. Next to `INT` or `TERM`, it is part of their finding;
- `QUIT`: a script ignores it when it has no handler, so it goes on after
  `QUIT` with or without one;
- a trap in a subshell, a pipeline or the background: the subshell's;
- a trap whose signal the traps right after it set again (`trap cleanup
  EXIT INT TERM`, then `trap 'exit 130' INT`): its handler never runs, see
  [`trap-overwritten`](../trap-overwritten/README.md).

A handler that re-raises the signal, or passes `TERM` on to the child the
script waits for. `reraise.sh` dies of `INT`, with status 130, before
`build done`:

```bash
#!/usr/bin/env bash
trap 'rm -f lock; trap - INT; kill -INT $$' INT
kill -INT $$
echo "build done"
```

In `entrypoint.sh`, the child dies of the `TERM` passed on, and the
script prints `child ended with 143`:

```bash
#!/usr/bin/env bash
sleep 5 &
child=$!
trap 'rm -f lock; kill -TERM "${child}"' TERM
kill -TERM $$
wait "${child}"
echo "child ended with $?"
```

A handler that sets a variable, one that only prints, a `HUP` handler
alone, and a handler set again right after. `flag.sh` runs step 1, then
stops before step 2 with status 130:

```bash
#!/usr/bin/env bash
stop=0
trap 'rm -f lock; stop=1' INT
for step in 1 2 3; do
  (( stop )) && { echo "stopped before step ${step}"; exit 130; }
  echo "step ${step}"
  kill -INT $$
done
```

`prints.sh` prints `not now`, then `step done`, and succeeds: Ctrl-C is
ignored there.

```bash
#!/usr/bin/env bash
trap 'echo "not now" >&2' INT
kill -INT $$
echo "step done"
```

`reload.sh` prints `reloaded`, then `serving`:

```bash
#!/usr/bin/env bash
trap 'rm -f cache; echo "reloaded"' HUP
kill -HUP $$
echo "serving"
```

In `again.sh`, the `INT` handler is `exit 130`: the script runs the
cleanup once, on `EXIT`, and ends with status 130.

```bash
#!/usr/bin/env bash
cleanup() { rm -f lock; echo "cleaned up"; }
trap cleanup EXIT INT
trap 'exit 130' INT
kill -INT $$
echo "build done"
```

`trap ''` ignores the signal: after `trap '' INT`, a script goes on after
`INT`, and succeeds. The resets, `trap - INT`, `trap INT` and
`trap 2 15`, give it back its default, which kills the script, with
status 130.

A script goes on after `QUIT`, with or without a handler: with none, bash
ignores it; with `trap "rm -f lock; echo handled" QUIT`, the handler runs,
then the script goes on, and succeeds.

## Resources

- [Bash manual: Signals](https://www.gnu.org/software/bash/manual/bash.html#Signals)
- [Bash manual: Exit Status](https://www.gnu.org/software/bash/manual/bash.html#Exit-Status):
  a command that dies of signal N has the status 128+N.
- [Proper handling of SIGINT/SIGQUIT](https://www.cons.org/cracauer/sigint.html):
  why a script should die of the signal it got.
