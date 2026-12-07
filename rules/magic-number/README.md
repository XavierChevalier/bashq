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

```bash file=retry.sh
#!/usr/bin/env bash
tries="$1"
if (( tries > 5 )); then
  echo "giving up" >&2
  exit 1
fi
```

```console
$ bashq check --rule magic-number retry.sh
retry.sh:3:15 note 5 is a magic number: name it with a readonly constant [magic-number]

✗ 1 issue: magic-number 1 (1 file, 0 functions)
$ bash retry.sh 5; echo "exit status: $?"
exit status: 0
$ bash retry.sh 6; echo "exit status: $?"
giving up
exit status: 1
```

## How to fix it

Name the number with a constant: `readonly MAX_TRIES=5`, then
`(( tries > MAX_TRIES ))`.

### Compliant solution

```bash file=retry.sh
#!/usr/bin/env bash
readonly MAX_TRIES=5
tries="$1"
if (( tries > MAX_TRIES )); then
  echo "giving up" >&2
  exit 1
fi
```

The same results:

```console
$ bashq check --rule magic-number retry.sh
✓ No issues (1 file, 0 functions)
$ bash retry.sh 5; echo "exit status: $?"
exit status: 0
$ bash retry.sh 6; echo "exit status: $?"
giving up
exit status: 1
```

## What bashq reports

The numbers read in `(( … ))`, `$(( … ))`, `let` (its quoted expressions
too: `let 'n = x * 8'`), `for (( … ))`, and the operands of `-eq`, `-ne`,
`-lt`, `-le`, `-gt`, `-ge` in `[[ … ]]`, `[ … ]` and `test`:

```bash file=read.sh
#!/usr/bin/env bash
(( n > 11 ))
echo "$(( secs / 12 ))"
let 'm = n * 13'
for (( i = 0; i < 14; i++ )); do :; done
[[ $n -ge 15 ]]
[ "$n" -lt 16 ]
test "$n" -ne 17
```

```console
$ bashq check --rule magic-number read.sh
read.sh:2:8 note 11 is a magic number: name it with a readonly constant [magic-number]
read.sh:3:18 note 12 is a magic number: name it with a readonly constant [magic-number]
read.sh:4:5 note 13 is a magic number: name it with a readonly constant [magic-number]
read.sh:5:19 note 14 is a magic number: name it with a readonly constant [magic-number]
read.sh:6:11 note 15 is a magic number: name it with a readonly constant [magic-number]
read.sh:7:12 note 16 is a magic number: name it with a readonly constant [magic-number]
read.sh:8:15 note 17 is a magic number: name it with a readonly constant [magic-number]

✗ 7 issues: magic-number 7 (1 file, 0 functions)
```

A quoted `let` expression is arithmetic for bash, as unquoted:

```console
$ bash -c "n=2; let 'm = n * 13'; echo \"\$m\""
26
```

## What is not reported

- 0, 1, 2 and -1;
- a number assigned to a variable, which names it: `(( max = 5 ))`,
  `let limit=40`;
- a number compared with `$#` (the count of arguments) or `$?` (a status,
  compared with 126, 127, 128…);
- array indexes, exit statuses and the arguments of commands (`sleep 5`,
  `head -n 20`), which are not computations.

```bash file=exempt.sh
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

```console
$ bashq check --rule magic-number exempt.sh
✓ No issues (1 file, 0 functions)
```

`$#` is the count of arguments, and `$?` holds statuses whose numbers are
the shell's own: 126 for a command that cannot run, 127 for one not found,
128 plus the signal for one killed by a signal (143 = 128 + 15, SIGTERM).

```console
$ bash -c 'echo "$#"' _ a 'b c' d
3
$ printf 'echo hi\n' >not-executable
$ bash -c './not-executable; echo "$?"' 2>/dev/null
126
$ bash -c 'no-such-command-here; echo "$?"' 2>/dev/null
127
$ bash -c 'sleep 5 & kill -TERM "$!"; wait "$!"; echo "$?"'
143
```

## Resources

- [Bash manual: shell arithmetic](https://www.gnu.org/software/bash/manual/bash.html#Shell-Arithmetic)
- [Bash manual: exit status](https://www.gnu.org/software/bash/manual/bash.html#Exit-Status):
  "When a command terminates on a fatal signal whose number is N, Bash uses
  the value 128+N as the exit status."
