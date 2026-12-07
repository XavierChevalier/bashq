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

```bash file=fetch.sh
#!/usr/bin/env bash
sync_host() { [[ $1 != down ]]; }
for host in up down; do
  sync_host "${host}" &
done
wait
echo "synced"
```

```console
$ bashq check --rule wait-without-status fetch.sh
fetch.sh:6:1 warning wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it [wait-without-status]

✗ 1 issue: wait-without-status 1 (1 file, 1 function)
$ bash fetch.sh; echo "exit status: $?"
synced
exit status: 0
```

`wait` without a pid returns 0 when every command failed, under `set -e`
and in a condition too:

```console
$ bash -c 'false & (exit 3) &
> wait; echo "wait: $?"'
wait: 0
$ bash -c 'set -e
> (exit 3) &
> wait
> if wait; then echo "condition: true"; fi
> echo "went on"'; echo "exit status: $?"
condition: true
went on
exit status: 0
```

## How to fix it

Keep the pid of each command, wait for each, and check each status.

### Compliant solution

```bash file=fetch.sh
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

```console
$ bashq check --rule wait-without-status fetch.sh
✓ No issues (1 file, 1 function)
$ bash fetch.sh; echo "exit status: $?"
failed=1
exit status: 1
```

## What bashq reports

`wait` without a pid, in any case, under `set -e` and in a condition too,
when the file starts background commands, as in the noncompliant example.

`wait "$pid"` whose status is not read: not the condition of an `if`,
`while` or `until`, nor an operand of `&&` or `||`, and the next command
does not read `$?`. Its failure then goes unnoticed:

```bash file=unchecked.sh
#!/usr/bin/env bash
false & pid=$!
wait "$pid"
echo "done"
```

```console
$ bashq check --rule wait-without-status unchecked.sh
unchecked.sh:3:1 warning the status of wait is not checked: a failed background command goes unnoticed; use wait "$pid" || …, or set -e [wait-without-status]

✗ 1 issue: wait-without-status 1 (1 file, 0 functions)
$ bash unchecked.sh; echo "exit status: $?"
done
exit status: 0
$ bash -c '(exit 3) & pid=$!; wait "$pid"; echo "wait: $?"'
wait: 3
```

## What is not reported

A `wait "$pid"` whose status is read, as above, or in a file with `errexit`
(`set -e`, or `-e` in the shebang): there a failed `wait` stops the
script, and the status counts as checked. (The `-e` of a shebang only
holds when the file runs as a command, `./checked.sh`, not as
`bash checked.sh`.)

```bash file=checked.sh mode=755
#!/bin/bash -e
(exit 0) & pid=$!
wait "$pid"
(exit 3) & pid=$!
wait "$pid"
echo "done"
```

```bash file=read.sh
#!/usr/bin/env bash
(exit 3) & pid=$!
wait "$pid"
echo "status: $?"
(exit 4) & pid=$!
wait "$pid" || echo "failed: $?"
```

```console
$ bashq check --rule wait-without-status checked.sh read.sh
✓ No issues (2 files, 0 functions)
$ ./checked.sh; echo "exit status: $?"
exit status: 3
$ bash read.sh
status: 3
failed: 4
```

## Resources

- [Bash manual: Job Control Builtins](https://www.gnu.org/software/bash/manual/bash.html#Job-Control-Builtins),
  `wait`: "If id is not given, wait waits for all running background
  jobs … and the return status is zero."
