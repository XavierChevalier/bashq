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

```bash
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

bashq reports the line of the test, and the script prints the pairs of
different letters: `ac`, `ad`, `bc`, `bd`.

```text
pairs.sh:8 warning pairs nests control structures 5 deep (max 4) [nesting-depth]
```

## How to fix it

As for [cognitive complexity](../cognitive-complexity/README.md): return early
instead of wrapping the rest of the function in an `if`, and move inner
loops to functions of their own.

### Compliant solution

The inner loop moves to `pairs::of`, and the `case` and the `if` become
one early return. The function prints the same pairs, and bashq reports
nothing:

```bash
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

## What bashq reports

A function, or the code outside functions as `(top level)`, that opens
more control structures inside each other than the max. The finding is on
the line of the structure that goes over. Four levels pass: this `pairs`
is 4 deep.

```bash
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

The depth counts the structures open around a line, as in
[docs/metrics.md](../../docs/metrics.md#nesting-depth): this `f` is 3 deep.

```bash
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

The code outside functions is held to the same max:

```bash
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

```text
top.sh:6 warning (top level) nests control structures 5 deep (max 4) [nesting-depth]
```

## What is not reported

The levels around a function declared inside another one: it starts again
from 0, and its depth does not count in the function around it. Here
`outer` and `inner` are each 2 deep.

```bash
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

## Resources

- [docs/metrics.md](../../docs/metrics.md#nesting-depth): what opens a level.
