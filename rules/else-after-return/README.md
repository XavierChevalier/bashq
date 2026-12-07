[Documentation](../../docs/README.md) › [Rules](../README.md) › `else-after-return`

# else-after-return

| Reports | Default |
| --- | --- |
| an else after a branch that returns or exits | on, note |

## Why is this an issue?

Every branch of an `if` (and of its `elif`s) ends with `return`, `exit`,
`break` or `continue`, and an `else` follows. The `else` is useless: when
its body runs, no branch before it has left, so the same body after the
`fi` runs in exactly the same cases. Kept in the `else`, it is one level
more nested and reads as if it were a special case. The severity is `note`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Checks that the host of $1 answers.
host="${1:-}"

# Returns 1 without a host.
check_host() {
  if [[ -z $host ]]; then
    return 1
  else
    ssh "$host" true
  fi
}

check_host
```

Without a host, the function returns 1 and runs nothing; with one, it runs
the `else` body, `ssh`. bashq reports the `else`:

```text
sync.sh:9:3 note else after a branch that leaves: move its body after the fi [else-after-return]
```

## How to fix it

Move the body of the `else` after the `fi`, and drop the `else`. When the
`if` only guards a `return`, it can become one line: `[[ -n $host ]] ||
return 1`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Checks that the host of $1 answers.
host="${1:-}"

# Returns 1 without a host.
check_host() {
  [[ -n $host ]] || return 1
  ssh "$host" true
}

check_host
```

The script does the same in both cases: without a host it returns 1 and
runs nothing, with one it runs `ssh`.

## What bashq reports

The finding is on the `else`, when every branch before it ends with
`return`, `exit`, `break` or `continue`. A branch that ends with a
`{ …; return 1; }` group counts as leaving: the group runs in the same
shell, so its `return` leaves the function, and nothing after the group
runs.

```bash
#!/usr/bin/env bash
f() {
  if [[ -z $1 ]]; then
    { echo "no host" >&2; return 1; }
  else
    echo "host $1"
  fi
}
f "$1"
```

In a loop, `continue` and `break` leave the branch the same way:

```bash
#!/usr/bin/env bash
for f in "$@"; do
  if [[ ! -f $f ]]; then
    continue
  else
    echo "$f"
  fi
done
```

## What is not reported

If any branch does not leave, the `else` is needed: moved after the `fi`,
its body would also run after that branch. Here `f a` prints `one`; with
the `else` body moved after the `fi`, it would print `one` then `two`.

```bash
#!/usr/bin/env bash
f() {
  if [[ $1 == a ]]; then
    echo "one"
  elif [[ $1 == b ]]; then
    return 1
  else
    echo "two"
  fi
}
f "$1"
```

## Resources

- [Bash manual: Bourne Shell Builtins (`break`, `continue`, `return`)](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Builtins)
