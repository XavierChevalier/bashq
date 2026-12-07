[Documentation](../../docs/README.md) › [Rules](../README.md) › `retry-without-backoff`

# retry-without-backoff

| Reports | Default |
| --- | --- |
| a retry loop waits the same time between tries | on, note |

## Why is this an issue?

A retry loop waits the same time between tries. However long the service
fails, the tries keep coming at the same pace. When a service struggles,
every client retrying at that fixed pace keeps it down, and clients that
failed together retry together: the wait should grow with each try.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Waits for the new version to answer.
url="${1:?usage: deploy-check.sh <url>}"
for attempt in 1 2 3 4 5; do
  echo "try ${attempt}"
  curl -fsS --max-time 10 "${url}" && break
  sleep 2
done
```

While the service is down, as it would be while it struggles, the script
makes five tries, two seconds apart, whatever happens to the service.

## How to fix it

Back off: make the wait grow with each try, `sleep $((2 ** attempt))`.
Bound the whole wait with the number of tries, and add some randomness
(`$((RANDOM % 3))`) when many clients may retry together.

### Compliant solution

```bash
#!/usr/bin/env bash
# Waits for the new version to answer.
url="${1:?usage: deploy-check.sh <url>}"
for attempt in 1 2 3 4 5; do
  echo "try ${attempt}"
  curl -fsS --max-time 10 "${url}" && break
  sleep $((2 ** attempt))
done
```

Against the same service that is down, the waits are 2, 4, 8, 16 and 32
seconds: the wait doubles after each try.

## What bashq reports

A retry loop runs until a command succeeds: `until cmd; do …`, or any loop
with a `break` inside. Its `sleep` with a literal duration (`2`, `0.5`,
`5s`) is reported:

```text
deploy-check.sh:7:3 note retry waits a constant 2 between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt)) [retry-without-backoff]
```

This `until` loop is a retry too: bashq reports its `sleep 0.5`, and
against a service that is down, it waits 0.5 seconds before each new try,
then gives up with status 1.

```bash
#!/usr/bin/env bash
tries=0
until curl -fsS "${1:?usage: until.sh <url>}"; do
  tries=$((tries + 1))
  (( tries < 3 )) || exit 1
  sleep 0.5
done
```

## What is not reported

- a duration from an expansion, `$((attempt * 2))` or `"$delay"`: it is
  taken as a backoff;
- a loop without `break` whose condition is a test
  (`while [[ $i -lt 5 ]]`, `until [[ -f ready ]]`): it paces or polls, it
  does not retry, and runs its rounds whatever the command in it does;
- a `sleep` in an inner loop: it belongs to that loop.

```bash
#!/usr/bin/env bash
i=0
while [[ ${i} -lt 3 ]]; do
  curl -fsS "${1:?usage: pace.sh <url>}" || true
  i=$((i + 1))
  sleep 1
done
until [[ -f ready ]]; do
  sleep 1
  touch ready
done
```

The first loop runs its three rounds whatever `curl` does: it does not
stop on success, it paces. The second waits until `ready` exists.

## Resources

- [AWS Architecture Blog: Exponential Backoff And Jitter](https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/)
