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

```bash file=backup.sh
#!/usr/bin/env bash
# Starts or stops the backup service: backup.sh start|stop.
start() { echo "started"; }
stop() { echo "stopped"; }

case "$1" in
  start) start ;;
  stop) stop ;;
esac
```

The typo `stpo` passes with no message and status 0:

```console
$ bashq check --rule case-without-default backup.sh
backup.sh:6:1 warning case on an argument with no *) branch: an unexpected value passes silently; add *) with an error [case-without-default]

✗ 1 issue: case-without-default 1 (1 file, 2 functions)
$ bash backup.sh stpo; echo "exit status: $?"
exit status: 0
```

## How to fix it

Add a `*)` branch that says the value is unknown, on standard error, and
fails.

### Compliant solution

```bash file=backup.sh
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

```console
$ bashq check --rule case-without-default backup.sh
✓ No issues (1 file, 2 functions)
$ bash backup.sh stpo; echo "exit status: $?"
unknown command: stpo
exit status: 2
$ bash backup.sh stop; echo "exit status: $?"
stopped
exit status: 0
```

## What bashq reports

A `case` on an argument with no `*` pattern. A `*` pattern anywhere counts,
alone or among others (`help|*)`): it matches any value.

```bash file=among.sh
#!/usr/bin/env bash
case $1 in
  start) echo "started" ;;
  help|*) echo "usage: among.sh start" >&2; exit 2 ;;
esac
```

```console
$ bashq check --rule case-without-default among.sh
✓ No issues (1 file, 0 functions)
$ bash among.sh stpo; echo "exit status: $?"
usage: among.sh start
exit status: 2
```

A quoted `'*'` is a literal: it matches only a star, and does not count.

```bash file=quoted.sh
#!/usr/bin/env bash
case $1 in
  start) echo "started" ;;
  '*') echo "a star" ;;
esac
```

```console
$ bashq check --rule case-without-default quoted.sh
quoted.sh:2:1 warning case on an argument with no *) branch: an unexpected value passes silently; add *) with an error [case-without-default]

✗ 1 issue: case-without-default 1 (1 file, 0 functions)
$ bash quoted.sh stpo; echo "exit status: $?"
exit status: 0
$ bash quoted.sh '*'
a star
```

## What is not reported

A `case` on another variable, on `$0`, or on the output of a command
(`case $(kind "$1") in`): their values come from the script, not from the
user.

```bash file=others.sh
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

```console
$ bashq check --rule case-without-default others.sh
✓ No issues (1 file, 1 function)
```

## Resources

- [Bash manual: Conditional Constructs (`case`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
