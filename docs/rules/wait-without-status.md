[Documentation](../README.md) › [Rules](README.md) › `wait-without-status`

# wait-without-status

| Reports | Default |
| --- | --- |
| the status of a background command is never checked | on |

A `wait` whose status nobody reads. `wait "$pid"` returns the status of the
background command: ignored, its failure goes unnoticed.

```text
fetch.sh:20:3 warning the status of wait is not checked: a failed background command goes unnoticed; use wait "$pid" || …, or set -e [wait-without-status]
```

The status is read when the `wait` is the condition of an `if`, `while` or
`until`, an operand of `&&` or `||`, or when the next command reads `$?`.
In a file with `errexit` (`set -e`, or `-e` in the shebang), a failed
`wait` stops the script, and the status counts as checked.

`wait` without a pid always returns 0, whatever the commands it waited for
returned: it is reported in any case, under `set -e` and in a condition
too, when the file starts background commands.

```text
fetch.sh:30:1 warning wait without a pid always returns 0: the failures of the background commands are lost; wait for each pid and check it [wait-without-status]
```

**Fix it.**

```bash
pids=()
for host in "${hosts[@]}"; do
  sync_host "${host}" & pids+=("$!")
done
for pid in "${pids[@]}"; do
  wait "${pid}" || failed=1
done
```
