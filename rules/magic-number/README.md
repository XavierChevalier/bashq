[Documentation](../../docs/README.md) › [Rules](../README.md) › `magic-number`

# magic-number

| Reports | Default |
| --- | --- |
| a number with no name | on, note |

## Why is this an issue?

A number in a computation or a numeric comparison has no name:
`(( tries > 5 ))`, `[[ $n -ge 30 ]]`, `$(( secs / 60 ))`. The reader has to
guess what 5 is, and when it changes, every copy has to be found. A name
says what it is, and changing it happens in one place. Bash computes the
same with the name: this is a convention.

### Noncompliant code example

```bash
#!/usr/bin/env bash
tries="$1"
if (( tries > 5 )); then
  echo "giving up" >&2
  exit 1
fi
```

Run with 5, the script succeeds; with 6, it prints `giving up` and exits
with status 1.

```text
retry.sh:3:15 note 5 is a magic number: name it with a readonly constant [magic-number]
```

## How to fix it

Name the number with a constant: `readonly MAX_TRIES=5`, then
`(( tries > MAX_TRIES ))`.

### Compliant solution

```bash
#!/usr/bin/env bash
readonly MAX_TRIES=5
tries="$1"
if (( tries > MAX_TRIES )); then
  echo "giving up" >&2
  exit 1
fi
```

The results are the same: status 0 with 5; `giving up` and status 1
with 6.

## What bashq reports

The numbers read in `(( … ))`, `$(( … ))`, `let` (its quoted expressions
too: `let 'n = x * 8'`), `for (( … ))`, and the operands of `-eq`, `-ne`,
`-lt`, `-le`, `-gt`, `-ge` in `[[ … ]]`, `[ … ]` and `test`. Each number
from 11 to 17 below is reported, on its line:

```bash
#!/usr/bin/env bash
(( n > 11 ))
echo "$(( secs / 12 ))"
let 'm = n * 13'
for (( i = 0; i < 14; i++ )); do :; done
[[ $n -ge 15 ]]
[ "$n" -lt 16 ]
test "$n" -ne 17
```

```text
read.sh:2:8 note 11 is a magic number: name it with a readonly constant [magic-number]
```

A quoted `let` expression is arithmetic for bash, as unquoted: with `n=2`,
`let 'm = n * 13'` sets `m` to 26.

## What is not reported

- 0, 1, 2 and -1;
- a number assigned to a variable, which names it: `(( max = 5 ))`,
  `let limit=40`;
- a number compared with `$#` (the count of arguments) or `$?` (a status,
  compared with 126, 127, 128…);
- array indexes, exit statuses and the arguments of commands (`sleep 5`,
  `head -n 20`), which are not computations.

```bash
#!/usr/bin/env bash
(( n > 0 )); (( n == 1 )); (( n < 2 )); (( n != -1 ))
(( max = 5 ))
let limit=40
[[ $# -gt 3 ]]
(( $# > 3 ))
[ "$?" -eq 127 ]
echo "${arr[5]}"
sleep 5
head -n 20 file
exit 3
```

`$#` is the count of arguments (3 for `a 'b c' d`), and `$?` holds
statuses whose numbers are the shell's own: 126 for a command that cannot
run (a file without the execute permission), 127 for one not found, 128
plus the signal for one killed by a signal (143 = 128 + 15, SIGTERM).

## Resources

- [Bash manual: shell arithmetic](https://www.gnu.org/software/bash/manual/bash.html#Shell-Arithmetic)
- [Bash manual: exit status](https://www.gnu.org/software/bash/manual/bash.html#Exit-Status):
  "When a command terminates on a fatal signal whose number is N, Bash uses
  the value 128+N as the exit status."
