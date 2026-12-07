[Documentation](../../docs/README.md) › [Rules](../README.md) › `nesting-depth`

# nesting-depth

| Reports | Default |
| --- | --- |
| control structures are nested too deep | on, max 4 |

## Why is this an issue?

Each control structure opened inside another adds a condition the reader
has to keep in mind to know when a line runs. Past four levels, the code
drifts right and the conditions that guard a line are far above it. The
default of 4 allows a loop in a loop in an `if` in a `case`. The rule makes
no claim about what bash does; it bounds a depth.

### Noncompliant code example

A test followed by `&&` opens a structure too: here it is the fifth level.

```bash file=pairs.sh
#!/usr/bin/env bash
pairs() {
  case $1 in
    all)
      if [[ -n $2 ]]; then
        for x in a b; do
          for y in c d; do
            [[ $x != "$y" ]] && echo "$x$y"
          done
        done
      fi
      ;;
  esac
}
pairs all yes
```

```console
$ bashq check --rule nesting-depth pairs.sh
pairs.sh:8 warning pairs nests control structures 5 deep (max 4) [nesting-depth]

✗ 1 issue: nesting-depth 1 (1 file, 1 function)
$ bash pairs.sh
ac
ad
bc
bd
```

## How to fix it

As for [cognitive complexity](../cognitive-complexity/README.md): return early
instead of wrapping the rest of the function in an `if`, and move inner
loops to functions of their own.

### Compliant solution

The inner loop moves to `pairs::of`, and the `case` and the `if` become
one early return. The function prints the same pairs:

```bash file=pairs.sh
#!/usr/bin/env bash
pairs::of() {
  local y
  for y in c d; do
    [[ $1 != "$y" ]] && echo "$1$y"
  done
}
pairs() {
  [[ $1 == all && -n $2 ]] || return 0
  for x in a b; do
    pairs::of "$x"
  done
}
pairs all yes
```

```console
$ bashq check --rule nesting-depth pairs.sh
✓ No issues (1 file, 2 functions)
$ bash pairs.sh
ac
ad
bc
bd
```

## What bashq reports

A function, or the code outside functions as `(top level)`, that opens
more control structures inside each other than the max. The finding is on
the line of the structure that goes over. Four levels pass:

```bash file=allowed.sh
#!/usr/bin/env bash
pairs() {
  case $1 in
    all)
      if [[ -n $2 ]]; then
        for x in a b; do
          for y in c d; do
            echo "$x$y"
          done
        done
      fi
      ;;
  esac
}
```

```console
$ bashq check --rule nesting-depth allowed.sh
✓ No issues (1 file, 1 function)
$ bashq metrics --format tsv allowed.sh | cut -f3,7
function	nesting
pairs	4
```

The depth counts the structures open around a line, as in
[docs/metrics.md](../../docs/metrics.md#nesting-depth):

```bash file=depth.sh
f() {
  for x in "$@"; do         # depth 1
    if [[ -f $x ]]; then    # depth 2
      while read -r l; do   # depth 3
        :
      done <"$x"
    fi
  done
}
```

```console
$ bashq metrics --format tsv depth.sh | cut -f3,7
function	nesting
f	3
```

The code outside functions is held to the same max:

```bash file=top.sh
#!/usr/bin/env bash
for a in 1; do
  for b in 1; do
    for c in 1; do
      for d in 1; do
        for e in 1; do echo "$a$b$c$d$e"; done
      done
    done
  done
done
```

```console
$ bashq check --rule nesting-depth top.sh
top.sh:6 warning (top level) nests control structures 5 deep (max 4) [nesting-depth]

✗ 1 issue: nesting-depth 1 (1 file, 0 functions)
```

## What is not reported

The levels around a function declared inside another one: it starts again
from 0, and its depth does not count in the function around it.

```bash file=nested.sh
outer() {
  for a in 1; do
    for b in 2; do
      inner() {
        for c in 3; do
          if true; then :; fi
        done
      }
    done
  done
}
```

```console
$ bashq metrics --format tsv nested.sh | cut -f3,7
function	nesting
outer	2
inner	2
```

## Resources

- [docs/metrics.md](../../docs/metrics.md#nesting-depth): what opens a level.
