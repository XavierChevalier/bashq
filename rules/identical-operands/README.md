[Documentation](../../docs/README.md) › [Rules](../README.md) › `identical-operands`

# identical-operands

| Reports | Default |
| --- | --- |
| both sides of an operator are the same | on |

## Why is this an issue?

Both sides of an operator are the same, so the answer is known before it
runs: `[[ "$a" == "$a" ]]` is always true, `(( n - n ))` always 0,
`[[ -f $f ]] || [[ -f $f ]]` is one test. One side is probably a typo for
what should have been compared.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
# Says whether the checksum of $1 is the one of $2.
set -euo pipefail

# The two checksums.
a="$1"
b="$2"

[[ "$a" == "$a" ]] && echo "match" || echo "differ"
```

Two different checksums match:

```console
$ bashq check --rule identical-operands backup.sh
backup.sh:9:9 warning both sides of == are the same: one of them is probably a typo [identical-operands]

✗ 1 issue: identical-operands 1 (1 file, 0 functions)
$ bash backup.sh 1111 2222
match
```

## How to fix it

Compare with what was meant: `[[ $a == "$b" ]]`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Says whether the checksum of $1 is the one of $2.
set -euo pipefail

# The two checksums.
a="$1"
b="$2"

[[ $a == "$b" ]] && echo "match" || echo "differ"
```

```console
$ bashq check --rule identical-operands backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh 1111 2222
differ
$ bash backup.sh 1111 1111
match
```

## What bashq reports

Checked: the binary operators of `[[ ]]`, `[ ]` and `test`; the arithmetic
`-`, `/`, `%`, comparisons, `&&`, `||` and bit operators; `&&` and `||`
between two identical tests.

`[[ $a == $a ]]` is reported too. Unquoted, its right side is a pattern, so
it is not even always true: it is false when `$a` is `[ab]`.

```bash file=unquoted.sh
#!/usr/bin/env bash
a="$1"
[[ $a == $a ]] && echo "equal" || echo "not equal"
```

```console
$ bashq check --rule identical-operands unquoted.sh
unquoted.sh:3:7 warning both sides of == are the same: one of them is probably a typo [identical-operands]

✗ 1 issue: identical-operands 1 (1 file, 0 functions)
$ bash unquoted.sh abc
equal
$ bash unquoted.sh '[ab]'
not equal
```

`n - n` is 0 whatever `n` holds, so `(( n - n ))` always fails:

```bash file=minus.sh
n=$1
(( n - n )) && echo nonzero
```

```console
$ bashq check --rule identical-operands minus.sh
minus.sh:2:6 warning both sides of - are the same: one of them is probably a typo [identical-operands]

✗ 1 issue: identical-operands 1 (1 file, 0 functions)
$ for n in 0 7 -3 '1+1'; do bash -c 'n=$1; echo "$(( n - n ))"; (( n - n )); echo "status $?"' _ "$n"; done
0
status 1
0
status 1
0
status 1
0
status 1
```

The same test twice is one test:

```bash file=twice.sh
f=$1
[[ -f $f ]] || [[ -f $f ]]
```

```console
$ bashq check --rule identical-operands twice.sh
twice.sh:2:13 warning both sides of || are the same: one of them is probably a typo [identical-operands]

✗ 1 issue: identical-operands 1 (1 file, 0 functions)
$ touch present
$ for f in present missing; do bash -c '[[ -f $1 ]]; echo "$1: once $?"; [[ -f $1 ]] || [[ -f $1 ]]; echo "$1: twice $?"' _ "$f"; done
present: once 0
present: twice 0
missing: once 1
missing: twice 1
```

## What is not reported

`+` and `*`: `a * a` is a square, `a + a` a double, not constants.

```bash file=square.sh
a=$1
echo $(( a * a )) $(( a + a ))
```

```console
$ bashq check --rule identical-operands square.sh
✓ No issues (1 file, 0 functions)
$ bash square.sh 3
9 6
```

A side with a command substitution or `$RANDOM`: it may differ between
the two sides.

```bash file=subst.sh
#!/usr/bin/env bash
tick() { echo x >>ticks; wc -l <ticks; }
[[ $(tick) == $(tick) ]] && echo "equal" || echo "not equal"
RANDOM=1
(( RANDOM - RANDOM )) && echo "RANDOM - RANDOM is not 0"
```

```console
$ bashq check --rule identical-operands subst.sh
✓ No issues (1 file, 1 function)
$ bash subst.sh
not equal
RANDOM - RANDOM is not 0
```

Two literals (`test yes = yes`) are
[`constant-condition`](../constant-condition/README.md)'s:

```bash file=literals.sh
if test yes = yes; then echo always; fi
```

```console
$ bashq check --rule identical-operands literals.sh
✓ No issues (1 file, 0 functions)
$ bashq check --rule constant-condition literals.sh
literals.sh:1:4 warning this condition is made of literals: its answer never changes [constant-condition]

✗ 1 issue: constant-condition 1 (1 file, 0 functions)
$ bash literals.sh
always
```

## Resources

- [Bash manual: Conditional Constructs (`[[ … ]]`, patterns in `==`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
