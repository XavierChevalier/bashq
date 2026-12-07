[Documentation](../../docs/README.md) › [Rules](../README.md) › `collapsible-if`

# collapsible-if

| Reports | Default |
| --- | --- |
| an if holds only another if: join their conditions | on, note |

## Why is this an issue?

An `if` with no `elif` or `else` holds only another `if` with no `elif` or
`else`. One `if` with both conditions joined by `&&` does the same in every
case, with one level of nesting less, which is also one point of
[cognitive complexity](../cognitive-complexity/README.md) less. The severity is
`note`.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
# Uploads the archive of $1 when it exists and is not empty.

# Uploads an archive that exists and is not empty.
upload() {
  if [[ -f $1 ]]; then
    if [[ -s $1 ]]; then
      echo "uploading $1"
    fi
  fi
}

upload "$1"
```

```console
$ bashq check --rule collapsible-if backup.sh
backup.sh:6:3 note this if only holds another if: join their conditions with && [collapsible-if]

✗ 1 issue: collapsible-if 1 (1 file, 1 function)
$ touch empty.tar && echo data >full.tar
$ for archive in full.tar empty.tar missing.tar; do bash backup.sh "$archive"; echo "$archive: exit status $?"; done
uploading full.tar
full.tar: exit status 0
empty.tar: exit status 0
missing.tar: exit status 0
$ bashq metrics --format tsv backup.sh
path	line	function	cognitive	cyclomatic	lines	nesting
backup.sh	5	upload	3	3	7	2
```

## How to fix it

Join the conditions: `if a && b; then …; fi`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Uploads the archive of $1 when it exists and is not empty.

# Uploads an archive that exists and is not empty.
upload() {
  if [[ -f $1 ]] && [[ -s $1 ]]; then
    echo "uploading $1"
  fi
}

upload "$1"
```

The script does the same for every archive, and its function has one
point of cognitive complexity less:

```console
$ bashq check --rule collapsible-if backup.sh
✓ No issues (1 file, 1 function)
$ for archive in full.tar empty.tar missing.tar; do bash backup.sh "$archive"; echo "$archive: exit status $?"; done
uploading full.tar
full.tar: exit status 0
empty.tar: exit status 0
missing.tar: exit status 0
$ bashq metrics --format tsv backup.sh
path	line	function	cognitive	cyclomatic	lines	nesting
backup.sh	5	upload	2	3	5	1
```

`&&` runs the second condition only when the first is true, as the inner
`if` did. Each condition here prints its name, then succeeds or fails as
told:

```console
$ for a in true false; do for b in true false; do
>   nested=$(bash -c 'a() { echo a; $1; }; b() { echo b; $2; }; if a "$@"; then if b "$@"; then echo run; fi; fi' _ "$a" "$b" | paste -sd ' ' -)
>   joined=$(bash -c 'a() { echo a; $1; }; b() { echo b; $2; }; if a "$@" && b "$@"; then echo run; fi' _ "$a" "$b" | paste -sd ' ' -)
>   echo "$a $b: nested [$nested] joined [$joined]"
> done; done
true true: nested [a b run] joined [a b run]
true false: nested [a b] joined [a b]
false true: nested [a] joined [a]
false false: nested [a] joined [a]
```

## What bashq reports

The finding is on the outer `if`, when it has no `elif` or `else` and its
body is only an `if` with no `elif` or `else`.

## What is not reported

An `elif` or an `else` on either `if`: the conditions cannot be joined
without changing what runs. Here the `else` runs for a missing archive
only; joined, it would also run for an empty one:

```bash file=kept.sh
#!/usr/bin/env bash
if [[ -f $1 ]]; then
  if [[ -s $1 ]]; then
    echo "uploading $1"
  fi
else
  echo "no archive $1"
fi
```

```console
$ bashq check --rule collapsible-if kept.sh
✓ No issues (1 file, 0 functions)
$ bash kept.sh missing.tar
no archive missing.tar
$ bash kept.sh empty.tar
$ bash -c 'if [[ -f $1 ]] && [[ -s $1 ]]; then echo "uploading $1"; else echo "no archive $1"; fi' _ empty.tar
no archive empty.tar
```

## Resources

- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
