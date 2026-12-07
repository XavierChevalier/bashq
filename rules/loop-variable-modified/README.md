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

```bash file=backup.sh
#!/usr/bin/env bash
for f in a.txt b.txt; do
  f=${f%.txt}
  echo "item ${f}"
done
echo "after: ${f}"
```

```console
$ bashq check --rule loop-variable-modified backup.sh
backup.sh:3:3 warning f is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]

✗ 1 issue: loop-variable-modified 1 (1 file, 0 functions)
$ bash backup.sh
item a
item b
after: b
```

The body lost the file name: `a.txt` is no longer anywhere.

## How to fix it

Put the new value in another variable: `name=${f%.txt}`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
for f in a.txt b.txt; do
  name=${f%.txt}
  echo "item ${name} from ${f}"
done
```

```console
$ bashq check --rule loop-variable-modified backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh
item a from a.txt
item b from b.txt
```

## What bashq reports

Every assignment to the loop variable in the body counts: plain,
arithmetic (`(( x++ ))`), `read x`, a nested `for x`, and a `local x`.

```bash file=all.sh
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

```console
$ bashq check --rule loop-variable-modified all.sh
all.sh:4:13 warning x is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]
all.sh:5:8 warning x is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]
all.sh:6:9 warning x is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]
all.sh:7:11 warning x is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]

✗ 4 issues: loop-variable-modified 4 (1 file, 1 function)
```

Each of them changes the item:

```console
$ for x in 5; do read -r x <<<"line"; echo "$x"; done
line
$ for x in 5; do (( x++ )); echo "$x"; done
6
$ for x in 5; do for x in a b; do :; done; echo "$x"; done
b
```

A `local x` in the loop is not a new variable for each iteration. The loop
writes its first item into the global, which loses its value; `local f`
then makes a local, and the loop writes its next items into that local:

```console
$ bash -c 'g() { for f in a.txt b.txt; do local f=${f%.txt}; done; echo "in g: $f"; }; f=global; g; echo "global: $f"'
in g: b
global: a.txt
```

And a bare `local x` empties the item the first time:

```console
$ bash -c 'g() { for f in a b; do local f; echo "[$f]"; done; }; g'
[]
[b]
```

## What is not reported

- an assignment in a subshell, `( f=x )` or `$( f=y; … )`: it does not
  reach the loop;
- the counter of a C-style loop (`for ((i = 0; i < 3; i++))`), which is the
  loop's own.

```bash file=kept.sh
#!/usr/bin/env bash
for f in a.txt b.txt; do
  ( f=x )
  name=$(f=y; echo "${f}")
  echo "${f} ${name}"
done
for ((i = 0; i < 3; i++)); do echo "${i}"; done
```

```console
$ bashq check --rule loop-variable-modified kept.sh
✓ No issues (1 file, 0 functions)
$ bash kept.sh
a.txt y
b.txt y
0
1
2
```

## Resources

- [Bash manual: Looping Constructs](https://www.gnu.org/software/bash/manual/bash.html#Looping-Constructs)
- [Bash manual: Shell Functions](https://www.gnu.org/software/bash/manual/bash.html#Shell-Functions):
  dynamic scoping of `local`.
