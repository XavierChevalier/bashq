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

```bash
#!/usr/bin/env bash
# Says whether the checksum of $1 is the one of $2.
set -euo pipefail

# The two checksums.
a="$1"
b="$2"

[[ "$a" == "$a" ]] && echo "match" || echo "differ"
```

Two different checksums match: given `1111` and `2222`, the script prints
`match`.

```text
backup.sh:9:9 warning both sides of == are the same: one of them is probably a typo [identical-operands]
```

## How to fix it

Compare with what was meant: `[[ $a == "$b" ]]`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Says whether the checksum of $1 is the one of $2.
set -euo pipefail

# The two checksums.
a="$1"
b="$2"

[[ $a == "$b" ]] && echo "match" || echo "differ"
```

Given `1111` and `2222`, the script prints `differ`; given `1111` twice,
`match`.

## What bashq reports

Checked: the binary operators of `[[ ]]`, `[ ]` and `test`; the arithmetic
`-`, `/`, `%`, comparisons, `&&`, `||` and bit operators; `&&` and `||`
between two identical tests.

`[[ $a == $a ]]` is reported too. Unquoted, its right side is a pattern, so
it is not even always true: this script prints `equal` for `abc`, but
`not equal` for `[ab]`, a pattern that does not match itself.

```bash
#!/usr/bin/env bash
a="$1"
[[ $a == $a ]] && echo "equal" || echo "not equal"
```

`n - n` is 0 whatever `n` holds (`0`, `7`, `-3`, `1+1`), so `(( n - n ))`
always fails:

```bash
n=$1
(( n - n )) && echo nonzero
```

The same test twice is one test: its status is the status of the test
alone, for a file that exists and for one that does not.

```bash
f=$1
[[ -f $f ]] || [[ -f $f ]]
```

## What is not reported

`+` and `*`: `a * a` is a square, `a + a` a double, not constants. Given
`3`, this prints `9 6`.

```bash
a=$1
echo $(( a * a )) $(( a + a ))
```

A side with a command substitution or `$RANDOM`: it may differ between
the two sides. This script prints `not equal`, then
`RANDOM - RANDOM is not 0`.

```bash
#!/usr/bin/env bash
tick() { echo x >>ticks; wc -l <ticks; }
[[ $(tick) == $(tick) ]] && echo "equal" || echo "not equal"
RANDOM=1
(( RANDOM - RANDOM )) && echo "RANDOM - RANDOM is not 0"
```

Two literals (`test yes = yes`) are
[`constant-condition`](../constant-condition/README.md)'s:

```bash
if test yes = yes; then echo always; fi
```

```text
literals.sh:1:4 warning this condition is made of literals: its answer never changes [constant-condition]
```

## Resources

- [Bash manual: Conditional Constructs (`[[ … ]]`, patterns in `==`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
