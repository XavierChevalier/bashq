[Documentation](../README.md) › [Rules](README.md) › `retry-without-backoff`

# retry-without-backoff

| Reports | Default |
| --- | --- |
| a retry loop waits the same time between tries | on, note |

A retry loop waits the same time between tries. When a service struggles,
every client retrying at the same fixed pace keeps it down: the wait
should grow with each try.

```text
deploy-check.sh:7:3 note retry waits a constant 2 between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt)) [retry-without-backoff]
```

A retry loop runs until a command succeeds: `until cmd; do …`, or any loop
with a `break` inside. Its `sleep` with a literal duration (`2`, `0.5`,
`5s`) is reported. A duration from an expansion, `$((attempt * 2))` or
`"$delay"`, is taken as a backoff. A loop without `break` whose condition is
a test (`while [[ $i -lt 5 ]]`, `until [[ -f ready ]]`) paces or polls, it
does not retry, and is not reported. A `sleep` in an inner loop belongs to
that loop.

**Fix it.**

```bash
for attempt in 1 2 3 4 5; do
  curl -fsS --max-time 10 "${url}" && break
  sleep $((2 ** attempt))
done
```
