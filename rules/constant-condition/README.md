[Documentation](../../docs/README.md) › [Rules](../README.md) › `constant-condition`

# constant-condition

| Reports | Default |
| --- | --- |
| a condition is always true or always false | on |

## Why is this an issue?

A condition made only of literals gives the same answer on every run: its
branch always runs, or never does. It is often a variable whose `$` was
forgotten (`[[ -n name ]]` tests the word `name`, which is never empty), or
the leftover of a configure-time substitution (`if test "no" = yes`). The
script looks as if it decides something, and does not.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
name=$1
if [[ -n name ]]; then echo "named"; fi
if [[ yes ]]; then echo "yes"; fi
if [[ 1 -eq 1 ]]; then echo "one"; fi
if [ a = b ]; then echo "a is b"; fi
if (( 2 > 1 )); then echo "two"; fi
if test "no" = yes; then echo "configured"; fi
if true; then echo "true"; fi
if false; then echo "false"; fi
while false; do echo "while false"; break; done
until true; do echo "until true"; break; done
while (( 0 )); do echo "while 0"; break; done
```

```console
$ bashq check --rule constant-condition backup.sh
backup.sh:3:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:4:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:5:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:6:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:7:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:8:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:9:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:10:4 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:11:7 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:12:7 warning this condition is made of literals: its answer never changes [constant-condition]
backup.sh:13:7 warning this condition is made of literals: its answer never changes [constant-condition]

✗ 11 issues: constant-condition 11 (1 file, 0 functions)
$ bash backup.sh ""
named
yes
one
two
true
$ bash backup.sh backup
named
yes
one
two
true
$ name= yes= bash backup.sh 1
named
yes
one
two
true
```

Whatever the argument and the environment, the script prints the same
lines, and the three loops never run. With no name given, it still says
`named`.

## How to fix it

Test the variable that was meant (`[[ -n $name ]]`), or remove the dead
branch and keep the code that always runs.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
name=$1
if [[ -n $name ]]; then echo "named"; fi
```

```console
$ bashq check --rule constant-condition backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh ""
$ bash backup.sh backup
named
```

## What bashq reports

A test made only of literals, wherever it is: `[[ yes ]]`, `[[ -n x ]]`,
`[[ 1 -eq 1 ]]`, `[ a = b ]`, `test "no" = yes`, `(( 2 > 1 ))`. And the
condition of an `if`, `while` or `until` that is the command `true`, `:` or
`false` alone, or `(( ))` of a number: `if true`, `if false`, and loops
that never run (`while false`, `until true`, `while (( 0 ))`).

## What is not reported

- loops that never end (`while true`, `until false`, `while (( 1 ))`):
  they are [`unbounded-loop`](../unbounded-loop/README.md)'s;
- the words `true` and `false` alone in a test (`[[ true ]]`):
  [`boolean-literal`](../boolean-literal/README.md)'s;
- file tests (`[ -d /tmp ]`), which read the disk;
- a literal next to an expansion (`[[ -n "$x " ]]`), always true too, which
  ShellCheck reports (SC2157).

```bash file=kept.sh
#!/usr/bin/env bash
x=$1
while true; do break; done
until false; do break; done
while (( 1 )); do break; done
if [[ true ]]; then echo "true"; fi
if [ -d /tmp ]; then echo "tmp"; fi
if [[ -n "$x " ]]; then echo "x"; fi
```

```console
$ bashq check --rule constant-condition kept.sh
✓ No issues (1 file, 0 functions)
```

The endless loops do not end on their own, `timeout` stops them (status
124):

```console requires=timeout
$ timeout 0.2 bash -c 'while true; do :; done'; echo "exit status: $?"
exit status: 124
$ timeout 0.2 bash -c 'until false; do :; done'; echo "exit status: $?"
exit status: 124
$ timeout 0.2 bash -c 'while (( 1 )); do :; done'; echo "exit status: $?"
exit status: 124
```

A file test changes its answer with the disk:

```console
$ [ -d logs ]; echo "exit status: $?"
exit status: 1
$ mkdir logs && [ -d logs ]; echo "exit status: $?"
exit status: 0
```

A literal next to an empty expansion is never empty, and ShellCheck says
so:

```console
$ x=; [[ -n "$x " ]]; echo "exit status: $?"
exit status: 0
```

```console requires=shellcheck
$ shellcheck --format=gcc kept.sh | grep -o SC2157
SC2157
```

## Resources

- [Bash manual: Bash Conditional Expressions](https://www.gnu.org/software/bash/manual/bash.html#Bash-Conditional-Expressions)
- [ShellCheck SC2157](https://www.shellcheck.net/wiki/SC2157): argument
  to `-n` is always true due to literal strings.
