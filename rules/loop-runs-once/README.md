[Documentation](../../docs/README.md) › [Rules](../README.md) › `loop-runs-once`

# loop-runs-once

| Reports | Default |
| --- | --- |
| a loop always stops in its first iteration | on |

## Why is this an issue?

A `for`, `while` or `until` loop whose body ends with `break`, `return` or
`exit`, outside any `if`, never reaches a second iteration. Either the
`break` is a mistake, and the loop skips all its items but one, or the loop
is only there to take the first item, or to jump forward with `break`: a
loop that says "repeat" for code that runs once.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Prints the first log of the directory of $1.
cd "${1:-.}"
for f in *.log; do
  echo "${f}"
  break
done
```

In a directory with `a.log`, `b.log` and `c.log`, the script prints
`a.log` only: the loop runs its body once, whatever the number of items.

```text
find.sh:4:1 warning loop always stops in its first iteration: remove the loop, or the break at its end [loop-runs-once]
```

## How to fix it

If only the first item matters, take it directly: `set -- *.log` for the
first file, `read -r first < file` for the first line, which reads the
same line as a `while read` loop that breaks at once. If the loop is a way
to jump forward with `break` (a "one-time loop"), write a function and
`return` from it: `steps() { false || return; echo "step 2"; }` skips the
same steps as `while true; do false || break; echo "step 2"; break; done`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Prints the first log of the directory of $1.
cd "${1:-.}"
set -- *.log
echo "$1"
```

The script prints `a.log`, as the loop did.

## What bashq reports

The finding is on the loop, when its body ends with `break`, `return` or
`exit` outside any `if`. A `return` or an `exit` at the end stops the loop
too: this script prints `turn` twice, once per loop, and exits with 3.

```bash
#!/usr/bin/env bash
first() {
  while true; do
    echo "turn"
    return
  done
}
first
until false; do
  echo "turn"
  exit 3
done
```

```text
loops.sh:3:3 warning loop always stops in its first iteration: remove the loop, or the return at its end [loop-runs-once]
loops.sh:9:1 warning loop always stops in its first iteration: remove the loop, or the exit at its end [loop-runs-once]
```

## What is not reported

A loop with a `continue` anywhere in its body: the `continue` can skip the
end. This loop finds the first file that exists, `logs/b.log`:

```bash
#!/usr/bin/env bash
for f in x.conf logs/b.log logs/c.log; do
  [[ -f $f ]] || continue
  echo "${f}"
  break
done
```

A `break` inside an `if`, which lets the loop go on while the condition is
false: this loop prints `x.conf`, then `logs/b.log`, and stops.

```bash
#!/usr/bin/env bash
for f in x.conf logs/b.log logs/c.log; do
  echo "${f}"
  if [[ -f $f ]]; then
    break
  fi
done
```

## Resources

- [Bash manual: Bourne Shell Builtins (`break`, `continue`, `return`)](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins)
