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

<!--
mktemp makes its directory here.

```bash run
export TMPDIR="$PWD"
```
-->

The build gets the signal while it runs: `kill` stands in for Ctrl-C, or
for the CI job that cancels it.

```bash file=build.sh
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

```console
$ bashq check --rule signal-trap-without-exit build.sh
build.sh:7:1 warning the handler of INT does not exit: after Ctrl-C the script goes on; trap the cleanup on EXIT only, or end the handler with exit 130 [signal-trap-without-exit]

✗ 1 issue: signal-trap-without-exit 1 (1 file, 1 function)
$ bash build.sh; echo "exit status: $?"
cleaned up
step 2 without the work directory
build done
cleaned up
exit status: 0
$ SIGNAL=TERM bash build.sh; echo "exit status: $?"
cleaned up
step 2 without the work directory
build done
cleaned up
exit status: 0
```

`set -e` does not save it: it stops the script only when the command the
signal interrupted fails, and a `kill` sent to the script alone interrupts
nothing.

```console
$ bash -e build.sh; echo "exit status: $?"
cleaned up
step 2 without the work directory
build done
cleaned up
exit status: 0
```

When the signal does interrupt a command, as `TERM` sent to the script and
to the `sleep` it runs (a CI runner signals the whole process group), the
handler runs, and the script goes on after the `sleep`; under `set -e`, the
`sleep` killed by `TERM` fails with 143, which stops it. (Ctrl-C sends
`INT` to the process group too, but a command run in the background of a
script, as here, ignores `INT`: the example sends `TERM`.)

```bash file=running.sh
#!/usr/bin/env bash
cleanup() { echo "cleaned up"; }
trap cleanup EXIT INT TERM
echo started >started
sleep 1
echo "build done"
```

```console requires=pgrep
$ term_while_running() {
>   rm -f started
>   bash "$@" 2>/dev/null &
>   local pid=$! i
>   for i in $(seq 20); do [[ -f started ]] && break; sleep 0.05; done
>   sleep 0.1
>   kill -TERM "$pid" $(pgrep -P "$pid")
>   wait "$pid"
> }
$ term_while_running running.sh; echo "exit status: $?"
cleaned up
build done
cleaned up
exit status: 0
$ term_while_running -e running.sh; echo "exit status: $?"
cleaned up
cleaned up
exit status: 143
```

## How to fix it

Trap the cleanup on `EXIT` only: bash runs the `EXIT` trap when `INT`,
`TERM` or `HUP` kills the script, then the script dies of the signal, as
its caller expects. If the signal needs a handler of its own, end it with
the status of a script the signal kills, 128 + its number: `exit 130` for
`INT`, `exit 143` for `TERM`, `exit 129` for `HUP`.

### Compliant solution

```bash file=build.sh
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

```console
$ bashq check --rule signal-trap-without-exit build.sh
✓ No issues (1 file, 1 function)
$ bash build.sh; echo "exit status: $?"
cleaned up
exit status: 130
$ { SIGNAL=TERM bash build.sh; } 2>/dev/null; echo "exit status: $?"
cleaned up
exit status: 143
$ { SIGNAL=HUP bash build.sh; } 2>/dev/null; echo "exit status: $?"
cleaned up
exit status: 129
```

The cleanup runs once, and the script dies of the signal. (The
`2>/dev/null` hides the notice the shell prints when a command dies of
`TERM` or `HUP`, whose wording varies.) A handler of
its own that ends with `exit 130` does the same; a bare `exit` keeps the
status of the last command before the signal, which can be 0:

```console
$ bash -c 'trap "echo cleaned up; exit 130" INT; true; kill -INT $$; echo "build done"'; echo "exit status: $?"
cleaned up
exit status: 130
$ bash -c 'trap "echo cleaned up; exit" INT; true; kill -INT $$; echo "build done"'; echo "exit status: $?"
cleaned up
exit status: 0
```

## What bashq reports

A trap is reported when it names `INT` or `TERM`, in any of the forms bash
accepts (`INT`, `SIGINT`, `int`, `2`; `TERM`, `15`), and bashq can read its
whole handler: a string, parsed as bash, or a function of the file,
followed into the functions of the file it calls. The handler runs at
least one command that changes something (`rm`, `umount`, `docker`…), and
nothing that ends the script. The finding is on the `trap`.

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
script waits for:

```bash file=reraise.sh
#!/usr/bin/env bash
trap 'rm -f lock; trap - INT; kill -INT $$' INT
kill -INT $$
echo "build done"
```

```bash file=entrypoint.sh
#!/usr/bin/env bash
sleep 5 &
child=$!
trap 'rm -f lock; kill -TERM "${child}"' TERM
kill -TERM $$
wait "${child}"
echo "child ended with $?"
```

A handler that sets a variable, one that only prints, a `HUP` handler
alone, and a handler set again right after:

```bash file=flag.sh
#!/usr/bin/env bash
stop=0
trap 'rm -f lock; stop=1' INT
for step in 1 2 3; do
  (( stop )) && { echo "stopped before step ${step}"; exit 130; }
  echo "step ${step}"
  kill -INT $$
done
```

```bash file=prints.sh
#!/usr/bin/env bash
trap 'echo "not now" >&2' INT
kill -INT $$
echo "step done"
```

```bash file=reload.sh
#!/usr/bin/env bash
trap 'rm -f cache; echo "reloaded"' HUP
kill -HUP $$
echo "serving"
```

```bash file=again.sh
#!/usr/bin/env bash
cleanup() { rm -f lock; echo "cleaned up"; }
trap cleanup EXIT INT
trap 'exit 130' INT
kill -INT $$
echo "build done"
```

```console
$ bashq check --rule signal-trap-without-exit reraise.sh entrypoint.sh flag.sh prints.sh reload.sh again.sh
✓ No issues (6 files, 1 function)
$ bash reraise.sh; echo "exit status: $?"
exit status: 130
$ bash entrypoint.sh
child ended with 143
$ bash flag.sh; echo "exit status: $?"
step 1
stopped before step 2
exit status: 130
$ bash prints.sh; echo "exit status: $?"
not now
step done
exit status: 0
$ bash reload.sh
reloaded
serving
$ bash again.sh; echo "exit status: $?"
cleaned up
exit status: 130
```

`trap ''` ignores the signal; the resets give it back its default, which
kills the script:

```console
$ bash -c "trap '' INT; kill -INT \$\$; echo 'went on'"; echo "exit status: $?"
went on
exit status: 0
$ for reset in 'trap - INT' 'trap INT' 'trap 2 15'; do
>   bash -c "trap 'rm -f lock' INT TERM; $reset; kill -INT \$\$; echo 'went on'"; echo "$reset: exit status $?"
> done
trap - INT: exit status 130
trap INT: exit status 130
trap 2 15: exit status 130
```

A script goes on after `QUIT`, with or without a handler:

```console
$ bash -c 'kill -QUIT $$; echo "went on"'; echo "exit status: $?"
went on
exit status: 0
$ bash -c 'trap "rm -f lock; echo handled" QUIT; kill -QUIT $$; echo "went on"'; echo "exit status: $?"
handled
went on
exit status: 0
```

## Resources

- [Bash manual: Signals](https://www.gnu.org/software/bash/manual/bash.html#Signals)
- [Bash manual: Exit Status](https://www.gnu.org/software/bash/manual/bash.html#Exit-Status):
  a command that dies of signal N has the status 128+N.
- [Proper handling of SIGINT/SIGQUIT](https://www.cons.org/cracauer/sigint.html):
  why a script should die of the signal it got.
