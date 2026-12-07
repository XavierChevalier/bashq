[Documentation](../../docs/README.md) › [Rules](../README.md) › `nested-ternary`

# nested-ternary

| Reports | Default |
| --- | --- |
| a ?: inside a ?: | on |

## Why is this an issue?

In `a ? 1 : b ? 2 : 3`, the reader must work out which `:` belongs to
which `?`, in an arithmetic expression that has no line breaks and no
names. One `?:` reads well; nested, the cases hide in punctuation. This is
a convention of style: bash computes both forms the same way.

### Noncompliant code example

```bash file=calc.sh
#!/usr/bin/env bash
echo $(( $1 < 0 ? -1 : $1 == 0 ? 0 : 1 ))
```

```console
$ bashq check --rule nested-ternary calc.sh
calc.sh:2:32 warning nested ?: operators: use an if [nested-ternary]

✗ 1 issue: nested-ternary 1 (1 file, 0 functions)
$ for n in -5 0 7; do bash calc.sh "$n"; done
-1
0
1
```

## How to fix it

Use an `if` / `elif`, or a `case`: each value gets its own line and its
own condition.

### Compliant solution

```bash file=calc.sh
#!/usr/bin/env bash
if (( $1 < 0 )); then
  echo -1
elif (( $1 == 0 )); then
  echo 0
else
  echo 1
fi
```

The `if` gives the values of the nested `?:`:

```console
$ bashq check --rule nested-ternary calc.sh
✓ No issues (1 file, 0 functions)
$ for n in -5 0 7; do bash calc.sh "$n"; done
-1
0
1
```

## What bashq reports

A `?:` inside another one, in its condition or in either of its values,
in `(( ))` or in `$(( ))`:

```bash file=all.sh
#!/usr/bin/env bash
(( x = a ? b ? 1 : 2 : 3 ))
y=$(( a ? 1 : b ? 2 : 3 ))
(( z = (a ? b : c) ? 1 : 2 ))
echo "${x} ${y} ${z}"
```

```console
$ bashq check --rule nested-ternary all.sh
all.sh:2:14 warning nested ?: operators: use an if [nested-ternary]
all.sh:3:17 warning nested ?: operators: use an if [nested-ternary]
all.sh:4:11 warning nested ?: operators: use an if [nested-ternary]

✗ 3 issues: nested-ternary 3 (1 file, 0 functions)
```

Each inner `?:` is reported once: three levels give two findings.

```bash file=deep.sh
#!/usr/bin/env bash
echo $(( a ? 1 : b ? 2 : c ? 3 : 4 ))
```

```console
$ bashq check --rule nested-ternary deep.sh
deep.sh:2:20 warning nested ?: operators: use an if [nested-ternary]
deep.sh:2:28 warning nested ?: operators: use an if [nested-ternary]

✗ 2 issues: nested-ternary 2 (1 file, 0 functions)
```

## What is not reported

A single `?:`, side by side with others or not.

```bash file=single.sh
#!/usr/bin/env bash
echo $(( $1 < 0 ? -1 : 1 )) $(( $1 == 0 ? 0 : 1 ))
```

```console
$ bashq check --rule nested-ternary single.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [Bash manual: Shell Arithmetic](https://www.gnu.org/software/bash/manual/bash.html#Shell-Arithmetic)
  (`expr ? expr : expr`).
