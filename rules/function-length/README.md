[Documentation](../../docs/README.md) › [Rules](../README.md) › `function-length`

# function-length

| Reports | Default |
| --- | --- |
| a function is too long to fit on a screen | on, max 70 |

## Why is this an issue?

A function that does not fit on a screen cannot be read at once: the
reader scrolls, and forgets the variables set at the top by the time they
are used at the bottom. A long function usually does several things, each
of which would be easier to name, test and reuse on its own. The default of
70 lines is a screen, as in
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md).
The rule makes no claim about what bash does; it bounds a length.

### Noncompliant code example

The functions of this page are long, so a helper writes them: `steps NAME
LINES` prints a function of that many lines, from its name to its closing
brace, made of steps announced by comments and separated by blank lines.

```bash file=steps.sh
steps() {
  local i
  echo "# Runs the steps."
  echo "$1() {"
  for ((i = 3; i <= $2; i++)); do
    case $((i % 3)) in
      0) echo "  # Step ${i}" ;;
      1) echo "  echo ${i}" ;;
      2) echo ;;
    esac
  done
  echo "}"
}
```

```console
$ source steps.sh
$ { echo '#!/usr/bin/env bash'; steps build 71; } >build.sh
$ head -n 9 build.sh
#!/usr/bin/env bash
# Runs the steps.
build() {
  # Step 3
  echo 4

  # Step 6
  echo 7
$ bashq check --rule function-length build.sh
build.sh:3 warning build is 71 lines long (max 70) [function-length]

✗ 1 issue: function-length 1 (1 file, 1 function)
```

## How to fix it

Split along the comments: a comment that announces a step ("# Upload the
archive") is usually the name of a function waiting to be extracted.

### Compliant solution

The steps go to two functions of 40 lines, which `build` calls:

```console
$ { echo '#!/usr/bin/env bash'; steps build::compile 40; steps build::package 40; } >build.sh
$ echo 'build() { build::compile; build::package; }' >>build.sh
$ bashq check --rule function-length build.sh
✓ No issues (1 file, 3 functions)
```

## What bashq reports

A function longer than the max, in lines, from the line of its name to
the line of its closing brace: 70 passes, 71 is reported. The finding is on
the line of the name.

```console
$ { echo '#!/usr/bin/env bash'; steps build 70; } >build.sh
$ bashq check --rule function-length build.sh
✓ No issues (1 file, 1 function)
```

Blank and comment lines count: of the 71 lines of this function, 23 are
commands.

```console
$ steps build 71 >build.sh
$ grep -c '^  echo' build.sh
23
$ bashq check --rule function-length build.sh
build.sh:2 warning build is 71 lines long (max 70) [function-length]

✗ 1 issue: function-length 1 (1 file, 1 function)
```

With the brace on the line after the name, the length still starts at the
name:

```console
$ { echo 'build()'; echo '{'; for i in $(seq 68); do echo "  echo $i"; done; echo '}'; } >build.sh
$ bashq check --rule function-length build.sh
build.sh:1 warning build is 71 lines long (max 70) [function-length]

✗ 1 issue: function-length 1 (1 file, 1 function)
```

## What is not reported

The comment above the function is not part of it: this file holds 72
lines, and its function 70.

```console
$ { echo '# Line 1 of the comment.'; steps build 70; } >build.sh
$ grep -c "" build.sh
72
$ bashq check --rule function-length build.sh
✓ No issues (1 file, 1 function)
```

## Resources

- [TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md),
  where the limit of 70 lines comes from.
- [docs/metrics.md](../../docs/metrics.md#length): how bashq measures a length.
