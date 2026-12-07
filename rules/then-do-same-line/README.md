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

```bash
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

bashq reports the `then` on line 4 and the `do` on line 8:

```text
backup.sh:4:1 note then is alone on its line: put it after the condition, `; then` [then-do-same-line]
backup.sh:8:1 note do is alone on its line: put it after the condition, `; do` [then-do-same-line]
```

## How to fix it

End the condition with `; then`, the list of the `for` with `; do`.

### Compliant solution

```bash
#!/usr/bin/env bash
file="$1"
if [[ -f "${file}" ]]; then
  echo "found ${file}"
fi
for host in a b; do
  echo "${host}"
done
```

Given an existing file, both scripts print the same lines: `found` and the
file's name, then `a` and `b`.

## What bashq reports

A `then` or a `do` on a later line than the end of the condition of its
`if`, `elif`, `while` or `until`, or of the list of its `for`.

## What is not reported

A condition over several lines with `; then` or `; do` at the end of its
last line:

```bash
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

The `for x in …; { …; }` form, which has no `do`, and which bash runs: it
prints `a` and `b` and succeeds.

```bash
#!/usr/bin/env bash
for host in a b; { echo "${host}"; }
```

## Resources

- [Google shell style guide: loops](https://google.github.io/styleguide/shellguide.html#loops)
- [Bash manual: conditional constructs](https://www.gnu.org/software/bash/manual/bash.html#Conditional-Constructs)
  and [looping constructs](https://www.gnu.org/software/bash/manual/bash.html#Looping-Constructs)
