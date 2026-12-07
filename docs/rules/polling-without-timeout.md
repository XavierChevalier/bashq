[Documentation](../README.md) › [Rules](README.md) › `polling-without-timeout`

# polling-without-timeout

| Reports | Default |
| --- | --- |
| a loop waits for a condition with no count and no deadline | on |

A `while` or `until` loop waits for something outside the script, a
service, a file, a job, and nothing ends it when that never comes. The day
the database does not start or the file is never written, the script hangs,
and the deploy or the CI job with it, until something kills it, with no
message to say what it waited for.

```text
deploy.sh:31:3 warning this loop waits for curl with no count and no deadline: it hangs forever when the condition never holds; count the tries, or check a deadline with $SECONDS [polling-without-timeout]
```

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
after "only meaningful in a `for', `while', or `until' loop", in a pipeline
(`… | break`) without a word. Neither is a bound. A
`continue 2` with no loop around the one checked starts it again. A
counter that only counts, `(( tries++ ))` or `tries=$((tries + 1))` with no
test, bounds nothing.

Not reported:

- a constant condition, `while true`, `until false`: it is
  [`unbounded-loop`](unbounded-loop.md)'s;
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

A bound bashq cannot see, the script run under `timeout` by its caller,
the `timeout-minutes` of a CI step, a watchdog that kills the script, a
function of another file that exits, goes in the [baseline](../baseline.md),
or better, in the loop, where every run gets it.

**Fix it.** Check a deadline, and fail with a message that says what did
not come:

```bash
# Before
while ! pg_isready -h db; do sleep 1; done

# After: 60 seconds, then a clear error
deadline=$((SECONDS + 60))
while ! pg_isready -h db; do
  ((SECONDS < deadline)) || { echo "db not ready after 60s" >&2; exit 1; }
  sleep 1
done
```

Or put the whole loop under a timeout:
`timeout 60 bash -c 'until pg_isready -h db; do sleep 1; done'`.
