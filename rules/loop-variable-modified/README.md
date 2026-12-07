[Documentation](../../docs/README.md) › [Rules](../README.md) › `loop-variable-modified`

# loop-variable-modified

| Reports | Default |
| --- | --- |
| a for loop variable is assigned in the loop | on |

## Why is this an issue?

The variable of a `for` loop is assigned inside the loop. From that line
on, the body works on another value than the item, a reader no longer
knows which one, and the next iteration overwrites it anyway. After the
loop, the variable holds what the body made of the last item.

### Noncompliant code example

`backup.sh`:

```bash
#!/usr/bin/env bash
for f in a.txt b.txt; do
  f=${f%.txt}
  echo "item ${f}"
done
echo "after: ${f}"
```

```text
backup.sh:3:3 warning f is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]
```

The script prints `item a`, `item b`, then `after: b`. The body lost the
file name: `a.txt` is no longer anywhere.

## How to fix it

Put the new value in another variable: `name=${f%.txt}`.

### Compliant solution

```bash
#!/usr/bin/env bash
for f in a.txt b.txt; do
  name=${f%.txt}
  echo "item ${name} from ${f}"
done
```

The body keeps both: it prints `item a from a.txt`, then
`item b from b.txt`.

## What bashq reports

Every assignment to the loop variable in the body counts: plain,
arithmetic (`(( x++ ))`), `read x`, a nested `for x`, and a `local x`.

```bash
#!/usr/bin/env bash
g() {
  for x in 1 2; do
    read -r x
    (( x++ ))
    for x in a; do :; done
    local x=0
  done
}
```

Each of them is reported on the name it assigns, and each changes the
item: `read -r x` puts the line read in `x`, `(( x++ ))` turns `5` into
`6`, and a nested `for x in a b` leaves `b` in `x`.

A `local x` in the loop is not a new variable for each iteration. The loop
writes its first item into the global, which loses its value; `local f`
then makes a local, and the loop writes its next items into that local. In
a function `g` that loops over `a.txt b.txt` with `local f=${f%.txt}`, `g`
ends with `f` at `b`, and the global `f` holds `a.txt`.

And a bare `local x` empties the item the first time: looping over `a b`
with `local f` in the body, the body sees an empty `f`, then `b`.

## What is not reported

- an assignment in a subshell, `( f=x )` or `$( f=y; … )`: it does not
  reach the loop;
- the counter of a C-style loop (`for ((i = 0; i < 3; i++))`), which is the
  loop's own.

```bash
#!/usr/bin/env bash
for f in a.txt b.txt; do
  ( f=x )
  name=$(f=y; echo "${f}")
  echo "${f} ${name}"
done
for ((i = 0; i < 3; i++)); do echo "${i}"; done
```

None of these is reported. The subshells leave the item: the script prints
`a.txt y`, `b.txt y`, then the counter, `0`, `1`, `2`.

## Resources

- [Bash manual: Looping Constructs](https://www.gnu.org/software/bash/manual/bash.html#Looping-Constructs)
- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions):
  dynamic scoping of `local`.
