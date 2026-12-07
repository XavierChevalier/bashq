[Documentation](../../docs/README.md) › [Rules](../README.md) › `background-not-waited`

# background-not-waited

| Reports | Default |
| --- | --- |
| a command runs in the background and is never waited for | on |

## Why is this an issue?

A command runs in the background (`cmd &`) and nothing after it in the
file waits for it. Its failure goes unnoticed, `set -e` or not, and the
script may end, and report success, while it still runs.

### Noncompliant code example

`fetch` takes a moment, writes its file, then fails with 3:

```bash file=fetch.sh
#!/usr/bin/env bash
set -euo pipefail
fetch() { sleep 0.3; touch fetched; return 3; }
fetch &
echo "started"
```

The script exits 0 before `fetch` is done, and its failure is lost:

```console
$ bashq check --rule background-not-waited fetch.sh
fetch.sh:4:1 warning command runs in the background and nothing waits for it: its failure goes unnoticed; wait for it, or disown it on purpose [background-not-waited]

✗ 1 issue: background-not-waited 1 (1 file, 1 function)
$ bash fetch.sh; echo "exit status: $?"; ls fetched 2>/dev/null || echo "not fetched yet"
started
exit status: 0
not fetched yet
$ sleep 0.6; ls fetched
fetched
```

## How to fix it

Keep the pid and wait for it: `fetch & pid=$!` … `wait "$pid"`. `wait`
returns the status of the command, which `set -e` then sees. For a daemon
the script leaves running, say so: `disown`, or `nohup`.

### Compliant solution

```bash file=fetch.sh
#!/usr/bin/env bash
set -euo pipefail
fetch() { sleep 0.3; touch fetched; return 3; }
fetch & pid=$!
echo "started"
wait "${pid}"
```

```console
$ rm -f fetched
$ bashq check --rule background-not-waited fetch.sh
✓ No issues (1 file, 1 function)
$ bash fetch.sh; echo "exit status: $?"; ls fetched
started
exit status: 3
fetched
```

## What bashq reports

A command run with `&` that no `wait` (any form), `disown` or `kill`
follows in the file.

## What is not reported

The command is handled when a `wait`, a `disown` or a `kill` comes after
it in the file. A command started with `nohup`, `setsid`, `daemonize` or
`start-stop-daemon` detaches on purpose and is not reported.

```bash file=daemon.sh
server &
disown
nohup worker &
```

```console
$ bashq check --rule background-not-waited daemon.sh
✓ No issues (1 file, 0 functions)
```

A hangup, the SIGHUP a closing terminal sends, kills a command with 129
(bash may also print a `Hangup` line); under `nohup`, it lives on:

```console
$ bash -c 'kill -HUP $$; echo "survived"'; echo "exit status: $?"
…
exit status: 129
$ nohup bash -c 'kill -HUP $$; echo "survived"' 2>/dev/null; echo "exit status: $?"
survived
exit status: 0
```

## Resources

- [Bash manual: Job Control Builtins](https://www.gnu.org/software/bash/manual/bash.html#Job-Control-Builtins),
  `wait` and `disown`
- [GNU coreutils: `nohup`](https://www.gnu.org/software/coreutils/manual/html_node/nohup-invocation.html)
