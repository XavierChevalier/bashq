[Documentation](../../docs/README.md) › [Rules](../README.md) › `identical-branches`

# identical-branches

| Reports | Default |
| --- | --- |
| two branches of an if or a case do the same thing | on |

## Why is this an issue?

Two branches of an `if` / `elif` / `else` chain, or two items of a `case`,
have the same body. One of them is probably a copy that was never edited;
if not, the two conditions are one, written twice, and a later change to
one branch will miss the other.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Backs up the database, or says what the command of $1 does.
set -euo pipefail

# Prints a step.
say() {
  echo "$*"
}

if [[ $1 == full ]]; then
  say "dump the database"
elif [[ $1 == help ]]; then
  say "usage: backup.sh full|daily|help"
elif [[ $1 == daily ]]; then
  say "dump the database"
fi
case $1 in
  full) say "upload" ;;
  help) ;;
  daily) say "upload" ;;
esac
```

`full` and `daily` do the same: dump the database, then upload. bashq
reports the later branch of each pair:

```text
backup.sh:14:1 warning this branch does the same as an earlier one: merge their conditions [identical-branches]
backup.sh:20:3 warning this branch does the same as an earlier one: join their patterns (a|b) [identical-branches]
```

## How to fix it

Merge the conditions (`if a || b; then`) or the patterns
(`full|daily)`), or fix the branch that was meant to differ.

### Compliant solution

```bash
#!/usr/bin/env bash
# Backs up the database, or says what the command of $1 does.
set -euo pipefail

# Prints a step.
say() {
  echo "$*"
}

if [[ $1 == full ]] || [[ $1 == daily ]]; then
  say "dump the database"
elif [[ $1 == help ]]; then
  say "usage: backup.sh full|daily|help"
fi
case $1 in
  full|daily) say "upload" ;;
  help) ;;
esac
```

The script prints the same as before for every argument: `full`, `daily`,
`help` or any other.

## What bashq reports

The later branch is reported. Bodies are compared once printed
canonically, so indentation, line breaks and comments do not matter: the
second branch here is reported.

```bash
if [[ $1 == a ]]; then
  echo "x"; echo "y"
elif [[ $1 == b ]]; then
  # the same steps
      echo "x"
      echo "y"
fi
```

## What is not reported

Bodies that differ in quoting: given `1  2`, `echo "$2"` prints `1  2` and
`echo $2` prints `1 2`.

```bash
if [[ $1 == a ]]; then
  echo "$2"
elif [[ $1 == b ]]; then
  echo $2
fi
```

`case` items that fall through (`;&`, `;;&`): they run more than their own
body, so they are not the same as another item. Here `a` prints `x` twice
and `y` twice, `b` prints `x` once.

```bash
case $1 in
  a) echo "x" ;&
  b) echo "x" ;;
esac
case $1 in
  a*) echo "y" ;;&
  *a) echo "y" ;;
esac
```

Empty `case` items, which only say that a value is expected:

```bash
case $1 in
  a) ;;
  b) ;;
  *) echo "other" ;;
esac
```

## Resources

- [Bash manual: Conditional Constructs (`if`, `case`, `;&`, `;;&`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
