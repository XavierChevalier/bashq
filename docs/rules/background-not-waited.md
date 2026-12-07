[Documentation](../README.md) › [Rules](README.md) › `background-not-waited`

# background-not-waited

| Reports | Default |
| --- | --- |
| a command runs in the background and is never waited for | on |

A command runs in the background (`cmd &`) and nothing after it in the
file waits for it. Its failure goes unnoticed, and the script may end, and
report success, while it still runs.

```text
fetch.sh:12:3 warning command runs in the background and nothing waits for it: its failure goes unnoticed; wait for it, or disown it on purpose [background-not-waited]
```

The command is handled when a `wait` (any form), a `disown` or a `kill`
comes after it in the file. A command started with `nohup`, `setsid`,
`daemonize` or `start-stop-daemon` detaches on purpose and is not
reported.

**Fix it.** Keep the pid and wait for it: `fetch & pid=$!` … `wait "$pid"`.
For a daemon the script leaves running, say so: `disown`, or `nohup`.
