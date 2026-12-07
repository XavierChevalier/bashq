[Documentation](../../docs/README.md) › [Rules](../README.md) › `inverted-condition`

# inverted-condition

| Reports | Default |
| --- | --- |
| a negated comparison that has an opposite operator | on, note |

## Why is this an issue?

A comparison behind a `!` makes the reader turn it around in their head:
`! [[ $n -le 3 ]]` is `[[ $n -gt 3 ]]`, `[[ ! $n -lt 3 ]]` is
`[[ $n -ge 3 ]]`, `! (( n < 3 ))` is `(( n >= 3 ))`,
`! [[ $1 != b ]]` is `[[ $1 == b ]]`. On numbers and strings the two forms
give the same answer. On a value that is not a whole number (`1.5`), bash
prints an error and the comparison fails: the `!` turns that failure into a
success, and the branch meant for large numbers runs.

### Noncompliant code example

`backup.sh`:

```bash
#!/usr/bin/env bash
n=$1
if ! [[ $n -le 3 ]]; then echo "more than 3"; fi
if [[ ! $n -lt 3 ]]; then echo "3 or more"; fi
if ! (( n < 3 )); then echo "not below 3"; fi
if ! [[ $1 != b ]]; then echo "b"; fi
```

Run with `4`, the script prints its three lines for large numbers. Run with
`1.5`, it prints them too, though `1.5` is not more than 3: each comparison
fails with an error, and its `!` makes the failure a success.

## How to fix it

Use the opposite operator and drop the `!`.

### Compliant solution

```bash
#!/usr/bin/env bash
n=$1
if [[ $n -gt 3 ]]; then echo "more than 3"; fi
if [[ $n -ge 3 ]]; then echo "3 or more"; fi
if (( n >= 3 )); then echo "not below 3"; fi
if [[ $1 == b ]]; then echo "b"; fi
```

On `1.5`, every comparison now fails and no branch runs. On numbers and
strings (`-1`, `0`, `2`, `3`, `4`, `10`, `a`, `b`, `x`, the empty string),
the fixed script answers as the old one did, line for line.

## What bashq reports

A comparison negated as a whole: `! [[ … ]]`, `! (( … ))`, `[[ ! … ]]`
(also around parentheses, `[[ ! ( … ) ]]`) or `(( !( … ) ))`, whose operator
has an opposite: `-eq`/`-ne`, `-lt`/`-ge`, `-le`/`-gt`, and `==` (or `=`)/`!=`
in `[[ ]]`; `==`/`!=`, `<`/`>=`, `<=`/`>` in `(( ))`. The finding is on the
`!` and names the operator to use:

```text
backup.sh:3:4 note negated comparison: use -gt instead of the ! [inverted-condition]
```

On a value that is not a number, the comparison fails with a syntax error,
the `!` makes it a success (status 0), and the opposite operator fails
(status 1), in `[[ ]]` as in `(( ))`.

## What is not reported

- negated file tests (`! [[ -f $f ]]`): there is no opposite operator;
- negated `&&` and `||` inside `[[ ]]`;
- string `<` and `>` in `[[ ]]`: `[[ a >= b ]]` does not parse, bash
  exits with status 2;
- negated commands (`! grep -q x -- "$f"`).

```bash
#!/usr/bin/env bash
f=$1
if ! [[ -f $f ]]; then echo "no file"; fi
if ! [[ $f == a && $f == b ]]; then echo "not both"; fi
if ! [[ $f < b ]]; then echo "not before b"; fi
if ! grep -q x -- "$f"; then echo "no x"; fi
```

## Resources

- [Bash manual: Bash Conditional Expressions](https://www.gnu.org/software/bash/manual/bash.html#Bash-Conditional-Expressions)
- [Bash manual: Shell Arithmetic](https://www.gnu.org/software/bash/manual/bash.html#Shell-Arithmetic)
