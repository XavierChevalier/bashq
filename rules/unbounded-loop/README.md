[Documentation](../../docs/README.md) › [Rules](../README.md) › `unbounded-loop`

# unbounded-loop

| Reports | Default |
| --- | --- |
| a loop has no upper bound: while true, while : | on |

## Why is this an issue?

A `while` or `until` loop whose condition is a constant never ends through
its condition: only a `break`, a `return` or an `exit` inside gets out. A
loop that waits for a service, polls a job or retries a download then waits
for ever the day the service does not come back, and the deploy hangs
instead of failing with a message.
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)
puts a limit on everything for that reason.

### Noncompliant code example

```bash
#!/usr/bin/env bash
wait_up() {
  local url="$1"
  while true; do
    curl -fs -o /dev/null "$url" && break
    sleep 2
  done
  echo "up: $url"
}
wait_up "$1"
```

While the service is down, `curl` fails at every turn, `true` always holds,
and the `break` is never reached: the script tries again every two seconds,
for ever, until something kills it.

## How to fix it

Put the bound in the condition, where a reader sees it: a number of tries
or a deadline, then a clear error.

### Compliant solution

```bash
#!/usr/bin/env bash
wait_up() {
  local url="$1" tries=0
  until curl -fs -o /dev/null "$url"; do
    tries=$((tries + 1))
    ((tries < 30)) || { echo "gave up on $url" >&2; return 1; }
    sleep 2
  done
  echo "up: $url"
}
wait_up "$1"
```

While the service is down, the script gives up after 30 tries, with a
pause between each, prints `gave up on <url>` and fails with status 1. When
the service is up, the first try succeeds and it goes on at once.

## What bashq reports

A `while` or `until` loop whose condition is one command among `true`, `:`,
`false` and `(( n ))` with a number, negated with `!` or not, that keeps
the loop running: `while true`, `while :`, `while (( 1 ))`, `until false`,
`while ! false`, `until ! true`. In this `loops.sh`:

```bash
#!/usr/bin/env bash
while true; do break; done
while :; do break; done
while (( 1 )); do break; done
until false; do break; done
while ! false; do break; done
until ! true; do break; done
```

```text
loops.sh:2:1 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
```

bashq reports each of the six, at its line. None of them ends through its condition,
however many times it is checked: only the `break` gets out. A `return` or
an `exit` gets out too.

Every such loop is reported, even one with a counter and a `break` inside:
the bound belongs in the condition. A daemon's main loop, unbounded on
purpose, goes in the [baseline](../../docs/baseline.md) or the rule's `exclude`.

## What is not reported

- a condition that can change, such as `while read -r line` or
  `while [[ $i -lt 3 ]]`: it is a bound, and ends the loop by itself;
- a list as condition, such as `until false && true`;
- the same words in a string, a heredoc or a comment: loops are read on the
  syntax tree.

```bash
#!/usr/bin/env bash
printf 'a\nb\n' >list
n=0
while read -r line; do n=$((n + 1)); done <list
echo "lines: $n"
i=0
while [[ $i -lt 3 ]]; do i=$((i + 1)); done
echo "i: $i"
until false && true; do break; done
echo "while true; do :; done"
cat <<'EOF'
while true; do :; done
EOF
# while true; do :; done
```

The first loop reads the two lines of `list`, the second stops when `i`
reaches 3, and the words in the string, the heredoc and the comment are only
text.

## Resources

- [Bash manual: Looping Constructs](https://www.gnu.org/software/bash/manual/bash.html#Looping-Constructs)
- [TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)
