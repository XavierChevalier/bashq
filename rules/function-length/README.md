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

`build.sh` holds a function of 71 lines, from its name to its closing
brace, made of steps announced by comments and separated by blank lines:

```bash
#!/usr/bin/env bash
# Runs the steps.
build() {
  # Step 3
  echo 4

  # Step 6
  echo 7

  # ... and so on, to step 69 and echo 70
}
```

```text
build.sh:3 warning build is 71 lines long (max 70) [function-length]
```

## How to fix it

Split along the comments: a comment that announces a step ("# Upload the
archive") is usually the name of a function waiting to be extracted.

### Compliant solution

The steps go to two functions of 40 lines, `build::compile` and
`build::package`, which `build` calls. No function is over 70 lines:

```bash
build::compile() {
  # Step 3
  echo 4
  # ... 40 lines in all
}

build::package() {
  # Step 3
  echo 4
  # ... 40 lines in all
}

build() { build::compile; build::package; }
```

## What bashq reports

A function longer than the max, in lines, from the line of its name to
the line of its closing brace: 70 passes, 71 is reported. The finding is on
the line of the name.

Blank and comment lines count: the 71 lines of `build` above hold 23
commands, and it is still reported.

With the brace on the line after the name, the length still starts at the
name: this function of 68 commands is 71 lines long, and reported on
line 1.

```bash
build()
{
  echo 1
  # ... echo 2 to echo 67
  echo 68
}
```

## What is not reported

The comment above the function is not part of it: a file of 72 lines, two
comment lines and a function of 70 lines, passes.

## Resources

- [TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md),
  where the limit of 70 lines comes from.
- [docs/metrics.md](../../docs/metrics.md#length): how bashq measures a length.
