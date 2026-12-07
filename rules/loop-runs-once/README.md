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

```bash file=find.sh
#!/usr/bin/env bash
# Prints the first log of the directory of $1.
cd "${1:-.}"
for f in *.log; do
  echo "${f}"
  break
done
```

```console
$ bashq check --rule loop-runs-once find.sh
find.sh:4:1 warning loop always stops in its first iteration: remove the loop, or the break at its end [loop-runs-once]

✗ 1 issue: loop-runs-once 1 (1 file, 0 functions)
$ mkdir logs && touch logs/a.log logs/b.log logs/c.log
$ bash find.sh logs
a.log
$ bash -c 'n=0; for i in 1 2 3; do n=$((n + 1)); break; done; echo "iterations: $n"'
iterations: 1
```

## How to fix it

If only the first item matters, take it directly: `set -- *.log` for the
first file, `read -r first < file` for the first line. If the loop is a way
to jump forward with `break` (a "one-time loop"), write a function and
`return` from it.

### Compliant solution

```bash file=find.sh
#!/usr/bin/env bash
# Prints the first log of the directory of $1.
cd "${1:-.}"
set -- *.log
echo "$1"
```

```console
$ bashq check --rule loop-runs-once find.sh
✓ No issues (1 file, 0 functions)
$ bash find.sh logs
a.log
```

`read` takes the first line of a file, as the loop did:

```console
$ printf '%s\n' one two three >lines
$ bash -c 'while read -r line; do echo "${line}"; break; done <lines'
one
$ bash -c 'read -r first <lines; echo "${first}"'
one
```

A function with `return` jumps forward as the one-time loop did:

```console
$ bash -c 'while true; do false || break; echo "step 2"; break; done; echo end'
end
$ bash -c 'steps() { false || return; echo "step 2"; }; steps; echo end'
end
```

## What bashq reports

The finding is on the loop, when its body ends with `break`, `return` or
`exit` outside any `if`. A `return` or an `exit` at the end stops the loop
too:

```bash file=loops.sh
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

```console
$ bashq check --rule loop-runs-once loops.sh
loops.sh:3:3 warning loop always stops in its first iteration: remove the loop, or the return at its end [loop-runs-once]
loops.sh:9:1 warning loop always stops in its first iteration: remove the loop, or the exit at its end [loop-runs-once]

✗ 2 issues: loop-runs-once 2 (1 file, 1 function)
$ bash loops.sh; echo "exit status: $?"
turn
turn
exit status: 3
```

## What is not reported

A loop with a `continue` anywhere in its body: the `continue` can skip the
end. This loop finds the first file that exists:

```bash file=skip.sh
#!/usr/bin/env bash
for f in x.conf logs/b.log logs/c.log; do
  [[ -f $f ]] || continue
  echo "${f}"
  break
done
```

```console
$ bashq check --rule loop-runs-once skip.sh
✓ No issues (1 file, 0 functions)
$ bash skip.sh
logs/b.log
```

A `break` inside an `if`, which lets the loop go on while the condition is
false:

```bash file=cond.sh
#!/usr/bin/env bash
for f in x.conf logs/b.log logs/c.log; do
  echo "${f}"
  if [[ -f $f ]]; then
    break
  fi
done
```

```console
$ bashq check --rule loop-runs-once cond.sh
✓ No issues (1 file, 0 functions)
$ bash cond.sh
x.conf
logs/b.log
```

## Resources

- [Bash manual: Bourne Shell Builtins (`break`, `continue`, `return`)](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins)
