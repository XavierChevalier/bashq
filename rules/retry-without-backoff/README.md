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

<!--
A service that is down: a curl that always fails, and a sleep that only
writes the time it was asked to wait to waits.log, so that the loops take
no time and need no network.

```bash run
mkdir -p stubs
printf '#!/bin/sh\nexit 7\n' >stubs/curl
printf '#!/bin/sh\necho "$1" >>"%s/waits.log"\n' "$PWD" >stubs/sleep
chmod +x stubs/curl stubs/sleep
PATH="$PWD/stubs:$PATH"
```
-->

```bash file=deploy-check.sh
#!/usr/bin/env bash
# Waits for the new version to answer.
url="${1:?usage: deploy-check.sh <url>}"
for attempt in 1 2 3 4 5; do
  echo "try ${attempt}"
  curl -fsS --max-time 10 "${url}" && break
  sleep 2
done
```

The service is down, as it would be while it struggles: here a `curl`
that always fails stands in for it, and a `sleep` that writes how long it
was asked to wait instead of waiting.

```console
$ bashq check --rule retry-without-backoff deploy-check.sh
deploy-check.sh:7:3 note retry waits a constant 2 between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt)) [retry-without-backoff]

✗ 1 issue: retry-without-backoff 1 (1 file, 0 functions)
$ bash deploy-check.sh http://127.0.0.1:1/health | tail -n 1; paste -sd ' ' waits.log
try 5
2 2 2 2 2
```

Five tries, two seconds apart, whatever happens to the service.

## How to fix it

Back off: make the wait grow with each try, `sleep $((2 ** attempt))`.
Bound the whole wait with the number of tries, and add some randomness
(`$((RANDOM % 3))`) when many clients may retry together.

### Compliant solution

```bash file=deploy-check.sh
#!/usr/bin/env bash
# Waits for the new version to answer.
url="${1:?usage: deploy-check.sh <url>}"
for attempt in 1 2 3 4 5; do
  echo "try ${attempt}"
  curl -fsS --max-time 10 "${url}" && break
  sleep $((2 ** attempt))
done
```

```console
$ rm -f waits.log
$ bashq check --rule retry-without-backoff deploy-check.sh
✓ No issues (1 file, 0 functions)
$ bash deploy-check.sh http://127.0.0.1:1/health | tail -n 1; paste -sd ' ' waits.log
try 5
2 4 8 16 32
```

The wait doubles after each try.

## What bashq reports

A retry loop runs until a command succeeds: `until cmd; do …`, or any loop
with a `break` inside. Its `sleep` with a literal duration (`2`, `0.5`,
`5s`) is reported.

```bash file=until.sh
#!/usr/bin/env bash
tries=0
until curl -fsS "${1:?usage: until.sh <url>}"; do
  tries=$((tries + 1))
  (( tries < 3 )) || exit 1
  sleep 0.5
done
```

```console
$ rm -f waits.log
$ bashq check --rule retry-without-backoff until.sh
until.sh:6:3 note retry waits a constant 0.5 between tries: it hammers a service that struggles; back off, sleep $((2 ** attempt)) [retry-without-backoff]

✗ 1 issue: retry-without-backoff 1 (1 file, 0 functions)
$ bash until.sh http://127.0.0.1:1/health; echo "exit status: $?"; paste -sd ' ' waits.log
exit status: 1
0.5 0.5
```

## What is not reported

- a duration from an expansion, `$((attempt * 2))` or `"$delay"`: it is
  taken as a backoff;
- a loop without `break` whose condition is a test
  (`while [[ $i -lt 5 ]]`, `until [[ -f ready ]]`): it paces or polls, it
  does not retry, and runs its rounds whatever the command in it does;
- a `sleep` in an inner loop: it belongs to that loop.

```bash file=pace.sh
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

```console
$ rm -f waits.log
$ bashq check --rule retry-without-backoff pace.sh
✓ No issues (1 file, 0 functions)
$ bash pace.sh http://127.0.0.1:1/health; echo "exit status: $?"; paste -sd ' ' waits.log
exit status: 0
1 1 1 1
```

The first loop runs its three rounds whatever `curl` does: it does not
stop on success, it paces.

## Resources

- [AWS Architecture Blog: Exponential Backoff And Jitter](https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/)
