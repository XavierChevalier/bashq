[Documentation](../../docs/README.md) › [Rules](../README.md) › `then-do-same-line`

# then-do-same-line

| Reports | Default |
| --- | --- |
| then or do alone on its line | on, note |

## Why is this an issue?

A `then` or a `do` stands on a line of its own, below its condition.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#loops)
puts it on the line of the `if`, `elif`, `for`, `while` or `until`, after
`;`, so that every block opens on the line that says what it is. It is a
layout convention: bash runs both layouts the same.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
file="$1"
if [[ -f "${file}" ]]
then
  echo "found ${file}"
fi
for host in a b
do
  echo "${host}"
done
```

```console
$ bashq check --rule then-do-same-line backup.sh
backup.sh:4:1 note then is alone on its line: put it after the condition, `; then` [then-do-same-line]
backup.sh:8:1 note do is alone on its line: put it after the condition, `; do` [then-do-same-line]

✗ 2 issues: then-do-same-line 2 (1 file, 0 functions)
$ touch present
$ bash backup.sh present
found present
a
b
```

## How to fix it

End the condition with `; then`, the list of the `for` with `; do`.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
file="$1"
if [[ -f "${file}" ]]; then
  echo "found ${file}"
fi
for host in a b; do
  echo "${host}"
done
```

The same output:

```console
$ bashq check --rule then-do-same-line backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh present
found present
a
b
```

## What bashq reports

A `then` or a `do` on a later line than the end of the condition of its
`if`, `elif`, `while` or `until`, or of the list of its `for`.

## What is not reported

A condition over several lines with `; then` or `; do` at the end of its
last line:

```bash file=long.sh
#!/usr/bin/env bash
if [[ -n "$1" ]] &&
  [[ -n "$2" ]]; then
  echo both
fi
while [[ -n "$1" ]] &&
  [[ -z "$2" ]]; do
  shift
done
```

```console
$ bashq check --rule then-do-same-line long.sh
✓ No issues (1 file, 0 functions)
```

The `for x in …; { …; }` form, which has no `do` and which bash runs:

```bash file=brace.sh
#!/usr/bin/env bash
for host in a b; { echo "${host}"; }
```

```console
$ bashq check --rule then-do-same-line brace.sh
✓ No issues (1 file, 0 functions)
$ bash brace.sh; echo "exit status: $?"
a
b
exit status: 0
```

## Resources

- [Google shell style guide: loops](https://google.github.io/styleguide/shellguide.html#loops)
- [Bash manual: conditional constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
  and [looping constructs](https://www.gnu.org/software/bash/manual/bash.html#Looping-Constructs)
