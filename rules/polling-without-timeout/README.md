[Documentation](../../docs/README.md) › [Rules](../README.md) › `polling-without-timeout`

# polling-without-timeout

| Reports | Default |
| --- | --- |
| a loop waits for a condition with no count and no deadline | on |

## Why is this an issue?

A `while` or `until` loop waits for something outside the script, a
service, a file, a job, and nothing ends it when that never comes. The day
the database does not start or the file is never written, the script hangs,
and the deploy or the CI job with it, until something kills it, with no
message to say what it waited for.

### Noncompliant code example

`pg_isready` here is a stand-in that always fails, as it does for a
database that never starts:

```bash file=bin/pg_isready mode=755
#!/usr/bin/env bash
echo "$*" >>"$HOME/pg_isready.calls"
exit 2
```

```bash file=wait.sh
#!/usr/bin/env bash
while ! pg_isready -h db; do sleep 1; done
echo "db ready"
```

The script is still waiting when `timeout` kills it after 2 seconds (status
124), still trying, and it has printed nothing:

```console
$ export PATH="$PWD/bin:$PATH"
$ bashq check --rule polling-without-timeout wait.sh
wait.sh:2:1 warning this loop waits for pg_isready with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS [polling-without-timeout]

✗ 1 issue: polling-without-timeout 1 (1 file, 0 functions)
$ timeout 2 bash wait.sh; echo "exit status: $?"
exit status: 124
$ (( $(wc -l <"$HOME/pg_isready.calls") >= 2 )) && echo "pg_isready tried again and again"
pg_isready tried again and again
```

## How to fix it

Check a deadline, and fail with a message that says what did not come. Or
put the whole loop under a timeout:
`timeout 60 bash -c 'until pg_isready -h db; do sleep 1; done'`.

### Compliant solution

The deadline is 60 seconds; the run below makes it 1 second, to keep the
page short:

```bash file=wait.sh
#!/usr/bin/env bash
deadline=$((SECONDS + 60))
while ! pg_isready -h db; do
  ((SECONDS < deadline)) || { echo "db not ready after 60s" >&2; exit 1; }
  sleep 1
done
echo "db ready"
```

```console
$ bashq check --rule polling-without-timeout wait.sh
✓ No issues (1 file, 0 functions)
$ sed 's/60/1/g' wait.sh >short.sh && timeout 5 bash short.sh; echo "exit status: $?"
db not ready after 1s
exit status: 1
```

`timeout` around the loop ends it too, with status 124:

```bash file=wait-timeout.sh
#!/usr/bin/env bash
timeout 60 bash -c 'until pg_isready -h db; do sleep 1; done'
```

```console
$ bashq check --rule polling-without-timeout wait-timeout.sh
✓ No issues (1 file, 0 functions)
$ timeout -s KILL 5 bash -c 'timeout 1 bash -c "until pg_isready -h db; do sleep 0.2; done"'; echo "exit status: $?"
exit status: 124
```

## What bashq reports

A loop is reported when all of these hold, one finding per loop, at its
`while` or `until`:

- **Its condition reads the world outside the script**: a command
  (`until curl …`, `while ! pg_isready`, `until out=$(curl …)`), a pipeline
  whose first command is one (`kubectl get pods | grep -q Running`), a file
  test (`[[ -f … ]]`, `[ ! -S … ]`, any of `-e -f -d -s -S -p -b -L…`), a
  command substitution in a test (`[[ $(docker inspect …) == healthy ]]`),
  a port opened with `/dev/tcp`, or a function of the file whose last
  command is one of these. In a `&&` or `||` list, every branch must be
  one: a variable next to a command may be a flag that ends the loop.
- **Its body waits**: it runs `sleep`, and nothing else than output
  (`echo`, `printf`, a function whose name says it logs: `log`,
  `log_info`, `ui::warn`), counters and tests, directly or through
  functions of the file.
- **Nothing bounds it**, as below.

| Bound | Where |
| --- | --- |
| a counter or a clock: arithmetic `(( tries++ < 30 ))`, a test on numbers `[[ $i -lt $max ]]`, `$SECONDS`, `$EPOCHSECONDS`, `date` | anywhere in the condition, joined with `&&` or `\|\|` |
| a test on a number, even before a command bashq cannot read: `(( SECONDS < deadline )) \|\| die` | in the body |
| `break`, `return`, `exit`, in an `if` on a counter or not; `break 2` or `continue 2` from a nested loop, when it reaches the loop | in the body |
| a function of the file that counts or exits | called in the condition or the body |
| the loop runs in the background (`{ until …; done; } &`), or in a function the file runs in the background (`wait_db &`) or under `timeout` (`timeout 60 bash -c wait_db`) | around the loop |

A `break` in a nested loop only leaves that loop, and in a subshell
`( … )` or a pipeline it leaves nothing, and bash goes on: in a subshell
after an error message, in a pipeline (`… | break`) without a word. Neither
is a bound. A `continue 2` with no loop around the one checked starts it
again. A counter that only counts, `(( tries++ ))` or
`tries=$((tries + 1))` with no test, bounds nothing. Each loop below runs
three times, whatever the `break`:

```console
$ bash -c 'n=0; while ((n++ < 3)); do ( break ); echo "after $n"; done' 2>/dev/null; echo "exit status: $?"
after 1
after 2
after 3
exit status: 0
$ bash -c 'n=0; while ((n++ < 3)); do ( break ); done' 2>&1 | grep -c 'only meaningful in a'
3
$ bash -c 'n=0; while ((n++ < 3)); do true | break; echo "after $n"; done'; echo "exit status: $?"
after 1
after 2
after 3
exit status: 0
$ bash -c 'n=0; while ((n++ < 3)); do for i in 1; do break; done; echo "after $n"; done'
after 1
after 2
after 3
$ bash -c 'n=0; while ((n++ < 3)); do continue 2; echo never; done; echo "n=$n"'; echo "exit status: $?"
n=4
exit status: 0
```

So bashq reports both loops here:

```bash file=subshell.sh
#!/usr/bin/env bash
until [[ -f /run/app.pid ]]; do
  ( break )
  sleep 1
done
tries=0
while ! pg_isready -h db; do
  (( tries++ ))
  sleep 1
done
```

```console
$ bashq check --rule polling-without-timeout subshell.sh
subshell.sh:2:1 warning this loop waits for /run/app.pid with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS [polling-without-timeout]
subshell.sh:7:1 warning this loop waits for pg_isready with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS [polling-without-timeout]

✗ 2 issues: polling-without-timeout 2 (1 file, 0 functions)
```

## What is not reported

- a constant condition, `while true`, `until false`: it is
  [`unbounded-loop`](../unbounded-loop/README.md)'s;
- a loop on the script's input or its own state: `while read -r line`,
  `getopts`, a test on a variable (`[[ $status != done ]]`), a variable the
  body sets (`until [[ -f part$i ]]` with `i=$((i + 1))`), `echo "$out" |
  grep`;
- a loop on the script's own background job, `kill -0 "$pid"` or
  `ps -p "$pid"` with `pid=$!`: it waits no longer than `wait` would;
- a loop with no `sleep`, or whose body does other work between its
  sleeps (`docker compose up`, `du`, a command or a function of another
  file): a worker or a monitor, not a wait;
- a loop in a string: `timeout 60 bash -c 'until …; done'` is bounded, and
  is not a loop of the file.

A loop on the script's own job ends with the job:

```bash file=job.sh
#!/usr/bin/env bash
sleep 0.3 &
pid=$!
while kill -0 "$pid" 2>/dev/null; do sleep 0.1; done
echo "job done"
```

```console
$ bashq check --rule polling-without-timeout job.sh
✓ No issues (1 file, 0 functions)
$ timeout 5 bash job.sh; echo "exit status: $?"
job done
exit status: 0
```

A bound bashq cannot see, the script run under `timeout` by its caller,
the `timeout-minutes` of a CI step, a watchdog that kills the script, a
function of another file that exits, goes in the [baseline](../../docs/baseline.md),
or better, in the loop, where every run gets it.

## Resources

- [GNU coreutils: `timeout`](https://www.gnu.org/software/coreutils/manual/html_node/timeout-invocation.html)
- [Bash manual: Bash Variables, `SECONDS`](https://www.gnu.org/software/bash/manual/bash.html#index-SECONDS)
