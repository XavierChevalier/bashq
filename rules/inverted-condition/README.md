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

```bash file=backup.sh
#!/usr/bin/env bash
n=$1
if ! [[ $n -le 3 ]]; then echo "more than 3"; fi
if [[ ! $n -lt 3 ]]; then echo "3 or more"; fi
if ! (( n < 3 )); then echo "not below 3"; fi
if ! [[ $1 != b ]]; then echo "b"; fi
```

```console
$ bashq check --rule inverted-condition backup.sh
backup.sh:3:4 note negated comparison: use -gt instead of the ! [inverted-condition]
backup.sh:4:7 note negated comparison: use -ge instead of the ! [inverted-condition]
backup.sh:5:4 note negated comparison: use >= instead of the ! [inverted-condition]
backup.sh:6:4 note negated comparison: use == instead of the ! [inverted-condition]

✗ 4 issues: inverted-condition 4 (1 file, 0 functions)
$ bash backup.sh 4
more than 3
3 or more
not below 3
$ bash backup.sh 1.5 2>/dev/null
more than 3
3 or more
not below 3
$ for v in -1 0 2 3 4 10 a b "" x; do echo "[$v] $(bash backup.sh "$v" | paste -sd,)"; done
[-1]
[0]
[2]
[3] 3 or more,not below 3
[4] more than 3,3 or more,not below 3
[10] more than 3,3 or more,not below 3
[a]
[b] b
[]
[x]
```

`1.5` is not more than 3, yet all three branches ran: each comparison
failed with an error, and its `!` made the failure a success.

## How to fix it

Use the opposite operator and drop the `!`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
n=$1
if [[ $n -gt 3 ]]; then echo "more than 3"; fi
if [[ $n -ge 3 ]]; then echo "3 or more"; fi
if (( n >= 3 )); then echo "not below 3"; fi
if [[ $1 == b ]]; then echo "b"; fi
```

```console
$ bashq check --rule inverted-condition backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh 4
more than 3
3 or more
not below 3
$ bash backup.sh 1.5 2>/dev/null
```

On `1.5`, every comparison now fails and no branch runs. On numbers and
strings, the fixed script answers as the old one did, line for line:

```console
$ for v in -1 0 2 3 4 10 a b "" x; do echo "[$v] $(bash backup.sh "$v" | paste -sd,)"; done
[-1]
[0]
[2]
[3] 3 or more,not below 3
[4] more than 3,3 or more,not below 3
[10] more than 3,3 or more,not below 3
[a]
[b] b
[]
[x]
```

## What bashq reports

A comparison negated as a whole: `! [[ … ]]`, `! (( … ))`, `[[ ! … ]]`
(also around parentheses, `[[ ! ( … ) ]]`) or `(( !( … ) ))`, whose operator
has an opposite: `-eq`/`-ne`, `-lt`/`-ge`, `-le`/`-gt`, and `==` (or `=`)/`!=`
in `[[ ]]`; `==`/`!=`, `<`/`>=`, `<=`/`>` in `(( ))`. The finding is on the
`!` and names the operator to use.

On a value that is not a number, the comparison fails with an error, the
`!` makes it a success, and the opposite operator fails:

```console
$ bash -c '! [[ $1 -lt 3 ]]' _ 1.5 2>&1 | grep -c "syntax error"
1
$ bash -c '! [[ $1 -lt 3 ]]' _ 1.5 2>/dev/null; echo "exit status: $?"
exit status: 0
$ bash -c '[[ $1 -ge 3 ]]' _ 1.5 2>/dev/null; echo "exit status: $?"
exit status: 1
$ bash -c '! (( $1 < 3 ))' _ 1.5 2>/dev/null; echo "exit status: $?"
exit status: 0
$ bash -c '(( $1 >= 3 ))' _ 1.5 2>/dev/null; echo "exit status: $?"
exit status: 1
```

## What is not reported

- negated file tests (`! [[ -f $f ]]`): there is no opposite operator;
- negated `&&` and `||` inside `[[ ]]`;
- string `<` and `>` in `[[ ]]`: `[[ a >= b ]]` does not parse;
- negated commands (`! grep -q x -- "$f"`).

```bash file=kept.sh
#!/usr/bin/env bash
f=$1
if ! [[ -f $f ]]; then echo "no file"; fi
if ! [[ $f == a && $f == b ]]; then echo "not both"; fi
if ! [[ $f < b ]]; then echo "not before b"; fi
if ! grep -q x -- "$f"; then echo "no x"; fi
```

```console
$ bashq check --rule inverted-condition kept.sh
✓ No issues (1 file, 0 functions)
$ bash -c '[[ a >= b ]]' 2>/dev/null; echo "exit status: $?"
exit status: 2
```

## Resources

- [Bash manual: Bash Conditional Expressions](https://www.gnu.org/software/bash/manual/bash.html#Bash-Conditional-Expressions)
- [Bash manual: Shell Arithmetic](https://www.gnu.org/software/bash/manual/bash.html#Shell-Arithmetic)
