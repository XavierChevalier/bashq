[Documentation](../../docs/README.md) › [Rules](../README.md) › `duplicate-condition`

# duplicate-condition

| Reports | Default |
| --- | --- |
| an if and elif chain tests the same condition twice | on |

## Why is this an issue?

An `elif` tests a condition already tested earlier in the same chain. When
the condition is true, the earlier branch runs; when it is false, it is
false the second time too: the branch of the `elif` never runs. It was
usually meant to test something else, and that case is not handled.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Says what the backup of the mode of $1 keeps.
set -euo pipefail

# Prints a line.
say() {
  echo "$*"
}

# The modes.
readonly FULL=full
readonly DAILY=daily

# The default number of days.
days=7
readonly MONTH=30

say "mode: $1"
say "kept by default: ${days} days"
if [[ $1 == "${FULL}" ]]; then
  say "keeps ${MONTH} days"
elif [[ $1 == "${FULL}" ]]; then
  say "keeps 7 days"
fi
```

The second branch never runs, whatever the mode: `full`, `daily`, any
other, or none, the script never prints `keeps 7 days`.

```text
backup.sh:22:1 warning this condition was already tested earlier in the chain: its branch never runs [duplicate-condition]
```

## How to fix it

Test what the branch was meant to test, or delete it.

### Compliant solution

```bash
#!/usr/bin/env bash
# Says what the backup of the mode of $1 keeps.
set -euo pipefail

# Prints a line.
say() {
  echo "$*"
}

# The modes.
readonly FULL=full
readonly DAILY=daily

# The default number of days.
days=7
readonly MONTH=30

say "mode: $1"
say "kept by default: ${days} days"
if [[ $1 == "${FULL}" ]]; then
  say "keeps ${MONTH} days"
elif [[ $1 == "${DAILY}" ]]; then
  say "keeps 7 days"
fi
```

With `daily`, the script now prints `keeps 7 days`.

## What bashq reports

Only conditions made of tests count: `[[ … ]]`, `[ … ]`, `test`,
`(( … ))`, joined with `&&`, `||` and `!`, with no `$( … )`, `$RANDOM` or
assignment. Those give the same answer twice.

## What is not reported

A condition that runs a command (`read`, `shift`, a function), reads
`$RANDOM`, or assigns, may answer differently the second time, and its
branch can run.

A function: here it fails the first time and succeeds the second, so the
script prints `second`.

```bash
#!/usr/bin/env bash
n=0
second() { n=$((n + 1)); ((n == 2)); }
if second; then
  echo "first"
elif second; then
  echo "second"
fi
```

`read`, which reads the next line: given the lines `no` and `yes`, this
script prints `second`.

```bash
#!/usr/bin/env bash
if read -r line && [[ $line == yes ]]; then
  echo "first"
elif read -r line && [[ $line == yes ]]; then
  echo "second"
fi
```

An assignment, and `$RANDOM`, which changes at each read: the first chain
prints `second`, and two reads of `$RANDOM` give two values.

```bash
#!/usr/bin/env bash
n=0
if (( n++ == 1 )); then
  echo "first"
elif (( n++ == 1 )); then
  echo "second"
fi
RANDOM=1
if (( RANDOM % 2 == 0 )); then
  echo "even"
elif (( RANDOM % 2 == 0 )); then
  echo "even later"
fi
```

A command substitution, which runs its command each time: the second
`tick` counts 2, and the script prints `second`.

```bash
#!/usr/bin/env bash
tick() { echo x >>ticks; wc -l <ticks; }
if [[ $(tick) -eq 2 ]]; then
  echo "first"
elif [[ $(tick) -eq 2 ]]; then
  echo "second"
fi
```

The same pattern twice in a `case` never runs either (with `full`, this
prints `first` only); ShellCheck reports it (SC2221, SC2222):

```bash
#!/usr/bin/env bash
case $1 in
  full) echo "first" ;;
  full) echo "second" ;;
esac
```

## Resources

- [ShellCheck SC2221](https://www.shellcheck.net/wiki/SC2221) and
  [SC2222](https://www.shellcheck.net/wiki/SC2222): a `case` pattern that
  overrides or is overridden by another.
- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
