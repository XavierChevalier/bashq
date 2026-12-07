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

```bash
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

The script uploads a full archive, and does nothing for an empty or a
missing one; it exits with 0 in all three cases. `upload` has a cognitive
complexity of 3 and a nesting of 2 (`bashq metrics`).

```text
backup.sh:6:3 note this if only holds another if: join their conditions with && [collapsible-if]
```

## How to fix it

Join the conditions: `if a && b; then …; fi`.

### Compliant solution

```bash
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

The script does the same for every archive, and `upload` has one point of
cognitive complexity less: 2.

`&&` runs the second condition only when the first is true, as the inner
`if` did: for each of the four answers of the two conditions, the nested
and the joined `if` run the same conditions, in the same order, and the
same body.

## What bashq reports

The finding is on the outer `if`, when it has no `elif` or `else` and its
body is only an `if` with no `elif` or `else`.

## What is not reported

An `elif` or an `else` on either `if`: the conditions cannot be joined
without changing what runs. Here the `else` runs for a missing archive
only; joined, it would also run for an empty one:

```bash
#!/usr/bin/env bash
if [[ -f $1 ]]; then
  if [[ -s $1 ]]; then
    echo "uploading $1"
  fi
else
  echo "no archive $1"
fi
```

## Resources

- [Bash manual: Conditional Constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
