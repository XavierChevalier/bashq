[Documentation](../README.md) › [Rules](README.md) › `signal-trap-without-exit`

# signal-trap-without-exit

| Reports | Default |
| --- | --- |
| an INT or TERM trap does not exit: the script goes on after Ctrl-C | on |

A trap gives `INT` or `TERM` a handler that does not end the script. Once
a signal has a handler, it no longer kills the script: bash runs the
handler, then goes on with the next command. With `trap cleanup EXIT INT
TERM` and a `cleanup` that only removes files, Ctrl-C, or a CI job
cancelled with `TERM`, removes the temporary files, then the script
carries on without them, runs the cleanup again when it ends, and exits
with status 0. `set -e` does not save it: it stops the script only when the
command the signal interrupted fails, and a `kill` sent to the script
alone interrupts nothing.

```text
build.sh:7:1 warning the handler of INT does not exit: after Ctrl-C the script goes on; trap the cleanup on EXIT only, or end the handler with exit 130 [signal-trap-without-exit]
```

A trap is reported when it names `INT` or `TERM`, in any of the forms bash
accepts (`INT`, `SIGINT`, `int`, `2`; `TERM`, `15`), and bashq can read its
whole handler: a string, parsed as bash, or a function of the file,
followed into the functions of the file it calls. The handler runs at
least one command that changes something (`rm`, `umount`, `docker`…), and
nothing that ends the script. The finding is on the `trap`.

Not reported:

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
  [`trap-overwritten`](trap-overwritten.md).

**Fix it.** Trap the cleanup on `EXIT` only: bash runs the `EXIT` trap when
`INT`, `TERM` or `HUP` kills the script, then the script dies of the
signal, as its caller expects. If the signal needs a handler of its own,
end it with the status of a script the signal kills, 128 + its number:
`exit 130` for `INT`, `exit 143` for `TERM`, `exit 129` for `HUP`. A bare
`exit` keeps the status of the last command before the signal, which can
be 0.

```bash
# Before: Ctrl-C removes the work directory, then the build goes on.
trap cleanup EXIT INT TERM

# After: Ctrl-C ends the script, and the EXIT trap removes the directory.
trap cleanup EXIT
```
