[Documentation](../README.md) › [Rules](README.md) › `unbounded-loop`

# unbounded-loop

| Reports | Default |
| --- | --- |
| a loop has no upper bound: while true, while : | on |

A `while` or `until` loop whose condition is a constant that never ends it:
only a `break`, a `return` or an `exit` inside gets out.

```text
deploy.sh:40:3 warning loop with no upper bound: bound it (a max count or a deadline) or assert one inside [unbounded-loop]
```

The conditions reported are one command among `true`, `:`, `false` and
`(( n ))` with a number, negated with `!` or not, that keeps the loop
running: `while true`, `while :`, `while (( 1 ))`, `until false`,
`while ! false`. They are read on the syntax tree, so the same words in a
string, a heredoc or a comment are not loops. A condition that can change,
such as `while read -r line` or `while [[ $i -lt 3 ]]`, is a bound and is
not reported.

[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)
puts a limit on everything: a loop that waits for a service, polls a job or
retries a download needs a number of tries or a deadline, or it hangs a
deploy forever the day the service does not come back. Every such loop is
reported, even one with a counter and a `break` inside: the bound belongs in
the condition, where a reader sees it. A daemon's main loop, unbounded on
purpose, goes in the [baseline](../baseline.md) or the rule's `exclude`.

**Fix it.** Put the bound in the condition:

```bash
# Before
while true; do
  curl -fsS "$url" && break
  sleep 2
done

# After: 30 tries, then a clear error
tries=0
until curl -fsS "$url"; do
  tries=$((tries + 1))
  ((tries < 30)) || { echo "gave up on $url" >&2; return 1; }
  sleep 2
done
```
