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

<!--
ssh is a stand-in on the PATH that prints how it was called: nothing
connects.

```bash run
mkdir -p bin
printf '%s\n' '#!/usr/bin/env bash' 'echo "ssh $*"' >bin/ssh
chmod +x bin/ssh
export PATH="$PWD/bin:$PATH"
```
-->

```bash file=sync.sh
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

`ssh` here is a stand-in that prints how it is called. Without a host the
function returns 1 and runs nothing; with one, it runs the `else` body:

```console
$ bashq check --rule else-after-return sync.sh
sync.sh:9:3 note else after a branch that leaves: move its body after the fi [else-after-return]

✗ 1 issue: else-after-return 1 (1 file, 1 function)
$ bash sync.sh; echo "exit status: $?"
exit status: 1
$ bash sync.sh web1; echo "exit status: $?"
ssh web1 true
exit status: 0
```

## How to fix it

Move the body of the `else` after the `fi`, and drop the `else`. When the
`if` only guards a `return`, it can become one line: `[[ -n $host ]] ||
return 1`.

### Compliant solution

```bash file=sync.sh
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

The script does the same in both cases:

```console
$ bashq check --rule else-after-return sync.sh
✓ No issues (1 file, 1 function)
$ bash sync.sh; echo "exit status: $?"
exit status: 1
$ bash sync.sh web1; echo "exit status: $?"
ssh web1 true
exit status: 0
```

## What bashq reports

The finding is on the `else`, when every branch before it ends with
`return`, `exit`, `break` or `continue`. A branch that ends with a
`{ …; return 1; }` group counts as leaving: the group runs in the same
shell, so its `return` leaves the function.

```bash file=group.sh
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

```console
$ bashq check --rule else-after-return group.sh
group.sh:5:3 note else after a branch that leaves: move its body after the fi [else-after-return]

✗ 1 issue: else-after-return 1 (1 file, 1 function)
$ bash -c 'f() { { echo "no host" >&2; return 1; }; echo "after the group"; }; f'; echo "exit status: $?"
no host
exit status: 1
```

In a loop, `continue` and `break` leave the branch the same way:

```bash file=loop.sh
#!/usr/bin/env bash
for f in "$@"; do
  if [[ ! -f $f ]]; then
    continue
  else
    echo "$f"
  fi
done
```

```console
$ bashq check --rule else-after-return loop.sh
loop.sh:5:3 note else after a branch that leaves: move its body after the fi [else-after-return]

✗ 1 issue: else-after-return 1 (1 file, 0 functions)
```

## What is not reported

If any branch does not leave, the `else` is needed: moved after the `fi`,
its body would also run after that branch.

```bash file=kept.sh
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

```console
$ bashq check --rule else-after-return kept.sh
✓ No issues (1 file, 1 function)
$ bash kept.sh a
one
$ bash -c 'f() { if [[ $1 == a ]]; then echo one; elif [[ $1 == b ]]; then return 1; fi; echo two; }; f a'
one
two
```
