[Documentation](../../docs/README.md) › [Rules](../README.md) › `wait-without-status`

# wait-without-status

| Reports | Default |
| --- | --- |
| the status of a background command is never checked | on |

## Why is this an issue?

A `wait` whose status nobody reads. `wait "$pid"` returns the status of the
background command: ignored, its failure goes unnoticed. `wait` without a
pid is worse: it always returns 0, whatever the commands it waited for
returned.

### Noncompliant code example

`sync_host` fails for the host `down`:

```bash
#!/usr/bin/env bash
sync_host() { [[ $1 != down ]]; }
for host in up down; do
  sync_host "${host}" &
done
wait
echo "synced"
```

The `wait` returns 0 all the same: the script prints `synced` and exits 0.
bashq reports it:

```text
fetch.sh:6:1 warning wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it [wait-without-status]
```

`wait` without a pid returns 0 when every command failed, under `set -e`
and in a condition too: a `set -e` script goes on past it, and
`if wait; then` takes the `then` branch.

## How to fix it

Keep the pid of each command, wait for each, and check each status.

### Compliant solution

```bash
#!/usr/bin/env bash
sync_host() { [[ $1 != down ]]; }
pids=()
for host in up down; do
  sync_host "${host}" & pids+=("$!")
done
failed=0
for pid in "${pids[@]}"; do
  wait "${pid}" || failed=1
done
echo "failed=${failed}"
exit "${failed}"
```

The `wait` for `down` fails: the script prints `failed=1` and exits 1.

## What bashq reports

`wait` without a pid, in any case, under `set -e` and in a condition too,
when the file starts background commands, as in the noncompliant example.

`wait "$pid"` whose status is not read: not the condition of an `if`,
`while` or `until`, nor an operand of `&&` or `||`, and the next command
does not read `$?`. Its failure then goes unnoticed:

```bash
#!/usr/bin/env bash
false & pid=$!
wait "$pid"
echo "done"
```

This script prints `done` and exits 0, though `wait "$pid"` returned the
status of `false`, 1 (it returns 3 for `(exit 3) &`). bashq reports:

```text
unchecked.sh:3:1 warning the status of wait is not checked: a failed background command goes unnoticed; use wait "$pid" || …, or set -e [wait-without-status]
```

## What is not reported

A `wait "$pid"` whose status is read, as above, or in a file with `errexit`
(`set -e`, or `-e` in the shebang): there a failed `wait` stops the
script, and the status counts as checked. (The `-e` of a shebang only
holds when the file runs as a command, `./checked.sh`, not as
`bash checked.sh`.) bashq reports neither of these files.

`checked.sh`, run as `./checked.sh`, stops at the second `wait` and exits
3, without printing `done`:

```bash
#!/bin/bash -e
(exit 0) & pid=$!
wait "$pid"
(exit 3) & pid=$!
wait "$pid"
echo "done"
```

`read.sh` prints `status: 3`, then `failed: 4`:

```bash
#!/usr/bin/env bash
(exit 3) & pid=$!
wait "$pid"
echo "status: $?"
(exit 4) & pid=$!
wait "$pid" || echo "failed: $?"
```

## Resources

- [Bash manual: Job Control Builtins](https://www.gnu.org/software/bash/manual/bash.html#Job-Control-Builtins),
  `wait`: "If id is not given, wait waits for all running background
  jobs … and the return status is zero."
