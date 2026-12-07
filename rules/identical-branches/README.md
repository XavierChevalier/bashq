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

```bash file=backup.sh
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

```console
$ bashq check --rule identical-branches backup.sh
backup.sh:14:1 warning this branch does the same as an earlier one: merge their conditions [identical-branches]
backup.sh:20:3 warning this branch does the same as an earlier one: join their patterns (a|b) [identical-branches]

✗ 2 issues: identical-branches 2 (1 file, 1 function)
$ for arg in full daily help other; do echo "== $arg"; bash backup.sh "$arg"; done
== full
dump the database
upload
== daily
dump the database
upload
== help
usage: backup.sh full|daily|help
== other
```

## How to fix it

Merge the conditions (`if a || b; then`) or the patterns
(`full|daily)`), or fix the branch that was meant to differ.

### Compliant solution

```bash file=backup.sh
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

The script does the same for every argument:

```console
$ bashq check --rule identical-branches backup.sh
✓ No issues (1 file, 1 function)
$ for arg in full daily help other; do echo "== $arg"; bash backup.sh "$arg"; done
== full
dump the database
upload
== daily
dump the database
upload
== help
usage: backup.sh full|daily|help
== other
```

## What bashq reports

The later branch is reported. Bodies are compared once printed
canonically, so indentation, line breaks and comments do not matter:

```bash file=layout.sh
if [[ $1 == a ]]; then
  echo "x"; echo "y"
elif [[ $1 == b ]]; then
  # the same steps
      echo "x"
      echo "y"
fi
```

```console
$ bashq check --rule identical-branches layout.sh
layout.sh:3:1 warning this branch does the same as an earlier one: merge their conditions [identical-branches]

✗ 1 issue: identical-branches 1 (1 file, 0 functions)
```

## What is not reported

Bodies that differ in quoting: `echo "$2"` and `echo $2` print `1  2`
differently.

```bash file=quoted.sh
if [[ $1 == a ]]; then
  echo "$2"
elif [[ $1 == b ]]; then
  echo $2
fi
```

```console
$ bashq check --rule identical-branches quoted.sh
✓ No issues (1 file, 0 functions)
$ bash quoted.sh a '1  2'
1  2
$ bash quoted.sh b '1  2'
1 2
```

`case` items that fall through (`;&`, `;;&`): they run more than their own
body, so they are not the same as another item.

```bash file=through.sh
case $1 in
  a) echo "x" ;&
  b) echo "x" ;;
esac
case $1 in
  a*) echo "y" ;;&
  *a) echo "y" ;;
esac
```

```console
$ bashq check --rule identical-branches through.sh
✓ No issues (1 file, 0 functions)
$ bash through.sh a
x
x
y
y
$ bash through.sh b
x
```

Empty `case` items, which only say that a value is expected:

```bash file=empty.sh
case $1 in
  a) ;;
  b) ;;
  *) echo "other" ;;
esac
```

```console
$ bashq check --rule identical-branches empty.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Conditional Constructs (`if`, `case`, `;&`, `;;&`)](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
