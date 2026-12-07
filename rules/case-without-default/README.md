[Documentation](../../docs/README.md) › [Rules](../README.md) › `case-without-default`

# case-without-default

| Reports | Default |
| --- | --- |
| a case on an argument has no *) branch | on |

## Why is this an issue?

A `case` on an argument (`$1`, `${2}`, `"$@"`…) has no `*)` branch. A value
it does not expect, a typo of the user, matches no pattern: the `case` does
nothing, prints nothing, and its status is 0. The user believes the command
ran.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Starts or stops the backup service: backup.sh start|stop.
start() { echo "started"; }
stop() { echo "stopped"; }

case "$1" in
  start) start ;;
  stop) stop ;;
esac
```

The typo `stpo` passes with no message and status 0.

```text
backup.sh:6:1 warning case on an argument with no *) branch: an unexpected value passes silently; add *) with an error [case-without-default]
```

## How to fix it

Add a `*)` branch that says the value is unknown, on standard error, and
fails.

### Compliant solution

```bash
#!/usr/bin/env bash
# Starts or stops the backup service: backup.sh start|stop.
start() { echo "started"; }
stop() { echo "stopped"; }

case "$1" in
  start) start ;;
  stop) stop ;;
  *) echo "unknown command: $1" >&2; exit 2 ;;
esac
```

The typo `stpo` now prints `unknown command: stpo` on standard error and
exits with 2; `stop` still prints `stopped`.

## What bashq reports

A `case` on an argument with no `*` pattern. A `*` pattern anywhere counts,
alone or among others (`help|*)`): it matches any value, and here `stpo`
prints the usage and exits with 2.

```bash
#!/usr/bin/env bash
case $1 in
  start) echo "started" ;;
  help|*) echo "usage: among.sh start" >&2; exit 2 ;;
esac
```

A quoted `'*'` is a literal: it matches only a star, and does not count.
Here `stpo` passes silently with status 0, and only `*` prints `a star`.

```bash
#!/usr/bin/env bash
case $1 in
  start) echo "started" ;;
  '*') echo "a star" ;;
esac
```

```text
quoted.sh:2:1 warning case on an argument with no *) branch: an unexpected value passes silently; add *) with an error [case-without-default]
```

## What is not reported

A `case` on another variable, on `$0`, or on the output of a command
(`case $(kind "$1") in`): their values come from the script, not from the
user.

```bash
#!/usr/bin/env bash
kind() { echo "file"; }
mode=fast
case $mode in
  fast) echo "fast" ;;
esac
case $0 in
  others.sh) echo "script" ;;
esac
case $(kind "$1") in
  file) echo "a file" ;;
esac
```

## Resources

- [Bash manual: Conditional Constructs (`case`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
