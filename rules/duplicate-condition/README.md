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

```bash file=backup.sh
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

The second branch never runs, whatever the mode:

```console
$ bashq check --rule duplicate-condition backup.sh
backup.sh:22:1 warning this condition was already tested earlier in the chain: its branch never runs [duplicate-condition]

✗ 1 issue: duplicate-condition 1 (1 file, 1 function)
$ for mode in full daily other ''; do bash backup.sh "$mode"; done | grep -c 'keeps 7 days'
0
```

## How to fix it

Test what the branch was meant to test, or delete it.

### Compliant solution

```bash file=backup.sh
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

```console
$ bashq check --rule duplicate-condition backup.sh
✓ No issues (1 file, 1 function)
$ bash backup.sh daily
mode: daily
kept by default: 7 days
keeps 7 days
```

## What bashq reports

Only conditions made of tests count: `[[ … ]]`, `[ … ]`, `test`,
`(( … ))`, joined with `&&`, `||` and `!`, with no `$( … )`, `$RANDOM` or
assignment. Those give the same answer twice.

## What is not reported

A condition that runs a command (`read`, `shift`, a function), reads
`$RANDOM`, or assigns, may answer differently the second time, and its
branch can run.

A function:

```bash file=fn.sh
#!/usr/bin/env bash
n=0
second() { n=$((n + 1)); ((n == 2)); }
if second; then
  echo "first"
elif second; then
  echo "second"
fi
```

```console
$ bashq check --rule duplicate-condition fn.sh
✓ No issues (1 file, 1 function)
$ bash fn.sh
second
```

`read`, which reads the next line:

```bash file=read.sh
#!/usr/bin/env bash
if read -r line && [[ $line == yes ]]; then
  echo "first"
elif read -r line && [[ $line == yes ]]; then
  echo "second"
fi
```

```console
$ bashq check --rule duplicate-condition read.sh
✓ No issues (1 file, 0 functions)
$ printf 'no\nyes\n' | bash read.sh
second
```

An assignment, and `$RANDOM`, which changes at each read:

```bash file=changing.sh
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

```console
$ bashq check --rule duplicate-condition changing.sh
✓ No issues (1 file, 0 functions)
$ bash changing.sh | head -n 1
second
$ bash -c 'RANDOM=1; a=$RANDOM; b=$RANDOM; [[ $a != "$b" ]] && echo "two reads differ"'
two reads differ
```

A command substitution, which runs its command each time:

```bash file=subst.sh
#!/usr/bin/env bash
tick() { echo x >>ticks; wc -l <ticks; }
if [[ $(tick) -eq 2 ]]; then
  echo "first"
elif [[ $(tick) -eq 2 ]]; then
  echo "second"
fi
```

```console
$ bashq check --rule duplicate-condition subst.sh
✓ No issues (1 file, 1 function)
$ bash subst.sh
second
```

The same pattern twice in a `case` never runs either; ShellCheck reports
it (SC2221, SC2222):

```bash file=twice.sh
#!/usr/bin/env bash
case $1 in
  full) echo "first" ;;
  full) echo "second" ;;
esac
```

```console requires=shellcheck
$ bash twice.sh full
first
$ shellcheck -f gcc twice.sh | grep -o 'SC222[12]'
SC2221
SC2222
```

## Resources

- [ShellCheck SC2221](https://www.shellcheck.net/wiki/SC2221) and
  [SC2222](https://www.shellcheck.net/wiki/SC2222): a `case` pattern that
  overrides or is overridden by another.
- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
