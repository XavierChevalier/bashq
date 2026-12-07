[Documentation](../../docs/README.md) › [Rules](../README.md) › `nested-ternary`

# nested-ternary

| Reports | Default |
| --- | --- |
| a ?: inside a ?: | on |

## Why is this an issue?

In `a ? 1 : b ? 2 : 3`, the reader must work out which `:` belongs to
which `?`, in an arithmetic expression that has no line breaks and no
names. One `?:` reads well; nested, the cases hide in punctuation. This is
a convention of style: both forms compute the same value.

### Noncompliant code example

```bash
#!/usr/bin/env bash
echo $(( $1 < 0 ? -1 : $1 == 0 ? 0 : 1 ))
```

It prints the sign of its argument: `-1` for `-5`, `0` for `0`, `1` for
`7`. bashq reports the inner `?:`:

```text
calc.sh:2:32 warning nested ?: operators: use an if [nested-ternary]
```

## How to fix it

Use an `if` / `elif`, or a `case`: each value gets its own line and its
own condition.

### Compliant solution

```bash
#!/usr/bin/env bash
if (( $1 < 0 )); then
  echo -1
elif (( $1 == 0 )); then
  echo 0
else
  echo 1
fi
```

The `if` gives the values of the nested `?:`, for every argument.

## What bashq reports

A `?:` inside another one, in its condition or in either of its values,
in `(( ))` or in `$(( ))`:

```bash
#!/usr/bin/env bash
(( x = a ? b ? 1 : 2 : 3 ))
y=$(( a ? 1 : b ? 2 : 3 ))
(( z = (a ? b : c) ? 1 : 2 ))
echo "${x} ${y} ${z}"
```

Each of the three lines is reported.

Each inner `?:` is reported once: three levels give two findings.

```bash
#!/usr/bin/env bash
echo $(( a ? 1 : b ? 2 : c ? 3 : 4 ))
```

## What is not reported

A single `?:`, side by side with others or not.

```bash
#!/usr/bin/env bash
echo $(( $1 < 0 ? -1 : 1 )) $(( $1 == 0 ? 0 : 1 ))
```

## Resources

- [Bash manual: Shell Arithmetic](https://www.gnu.org/software/bash/manual/bash.html#Shell-Arithmetic)
  (`expr ? expr : expr`).
