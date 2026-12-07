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

```bash
#!/usr/bin/env bash
while ! pg_isready -h db; do sleep 1; done
echo "db ready"
```

When the database never starts, `pg_isready` fails again and again and the
loop never ends: the script prints nothing, and only something from outside,
a `timeout` or a CI limit, stops it. bashq reports the loop:

```text
wait.sh:2:1 warning this loop waits for pg_isready with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS [polling-without-timeout]
```

## How to fix it

Check a deadline, and fail with a message that says what did not come. Or
put the whole loop under a timeout:
`timeout 60 bash -c 'until pg_isready -h db; do sleep 1; done'`.

### Compliant solution

```bash
#!/usr/bin/env bash
deadline=$((SECONDS + 60))
while ! pg_isready -h db; do
  ((SECONDS < deadline)) || { echo "db not ready after 60s" >&2; exit 1; }
  sleep 1
done
echo "db ready"
```

When the database is still not ready after 60 seconds, the script says so
on standard error and exits with status 1.

`timeout` around the loop ends it too, with status 124:

```bash
#!/usr/bin/env bash
timeout 60 bash -c 'until pg_isready -h db; do sleep 1; done'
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
is a bound: in `while ((n++ < 3)); do ( break ); done` the loop still runs
three times. A `continue 2` with no loop around the one checked starts it
again. A counter that only counts, `(( tries++ ))` or
`tries=$((tries + 1))` with no test, bounds nothing. So bashq reports both
loops here:

```bash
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

A loop on the script's own job ends with the job: in

```bash
#!/usr/bin/env bash
sleep 0.3 &
pid=$!
while kill -0 "$pid" 2>/dev/null; do sleep 0.1; done
echo "job done"
```

`kill -0` fails as soon as the `sleep 0.3` ends, and the loop with it.

A bound bashq cannot see, the script run under `timeout` by its caller,
the `timeout-minutes` of a CI step, a watchdog that kills the script, a
function of another file that exits, goes in the [baseline](../../docs/baseline.md),
or better, in the loop, where every run gets it.

## Resources

- [GNU coreutils: `timeout`](https://www.gnu.org/software/coreutils/manual/html_node/timeout-invocation.html)
- [Bash manual: Bash Variables, `SECONDS`](https://www.gnu.org/software/bash/manual/bash.html#index-SECONDS)
