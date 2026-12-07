[Documentation](../../docs/README.md) › [Rules](../README.md) › `function-comment`

# function-comment

| Reports | Default |
| --- | --- |
| a long function has no comment above it | on, max 20 |

## Why is this an issue?

A function longer than the max (default 20 lines) has no comment right
above it. Below 20 lines a good name is often enough; above, a reader needs
to know what the function does, what it takes and what it prints or returns
without reading it all, as
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-comments)
asks. The rule makes no claim about bash, which skips comments: they are
for the reader.

### Noncompliant code example

In `sync.sh`, `sync::all` starts at line 12 and is 32 lines long:

```bash
#!/usr/bin/env bash
echo "setup 0"
echo "setup 1"
echo "setup 2"
echo "setup 3"
echo "setup 4"
echo "setup 5"
echo "setup 6"
echo "setup 7"
echo "setup 8"
echo "setup 9"
sync::all() {
  echo "step 2"
  echo "step 3"
  echo "step 4"
  echo "step 5"
  echo "step 6"
  echo "step 7"
  echo "step 8"
  echo "step 9"
  echo "step 10"
  echo "step 11"
  echo "step 12"
  echo "step 13"
  echo "step 14"
  echo "step 15"
  echo "step 16"
  echo "step 17"
  echo "step 18"
  echo "step 19"
  echo "step 20"
  echo "step 21"
  echo "step 22"
  echo "step 23"
  echo "step 24"
  echo "step 25"
  echo "step 26"
  echo "step 27"
  echo "step 28"
  echo "step 29"
  echo "step 30"
  echo "step 31"
}
```

```text
sync.sh:12 warning sync::all is 32 lines long and has no comment above it: say what it does, its arguments and what it prints or returns (max 20) [function-comment]
```

## How to fix it

Write a comment right above the function: what it does, its arguments, and
what it prints or returns.

### Compliant solution

```bash
#!/usr/bin/env bash
echo "setup 0"
echo "setup 1"
echo "setup 2"
echo "setup 3"
echo "setup 4"
echo "setup 5"
echo "setup 6"
echo "setup 7"
echo "setup 8"
echo "setup 9"
# Uploads <version> to every host, then switches them to it.
# Arguments: [-n] <version> <host>...; -n prints instead.
# Returns 1 when an upload fails, 2 on bad usage.
sync::all() {
  echo "step 2"
  echo "step 3"
  echo "step 4"
  echo "step 5"
  echo "step 6"
  echo "step 7"
  echo "step 8"
  echo "step 9"
  echo "step 10"
  echo "step 11"
  echo "step 12"
  echo "step 13"
  echo "step 14"
  echo "step 15"
  echo "step 16"
  echo "step 17"
  echo "step 18"
  echo "step 19"
  echo "step 20"
  echo "step 21"
  echo "step 22"
  echo "step 23"
  echo "step 24"
  echo "step 25"
  echo "step 26"
  echo "step 27"
  echo "step 28"
  echo "step 29"
  echo "step 30"
  echo "step 31"
}
```

bashq does not report it.

## What bashq reports

A function of more than `max` lines, counted from the line of its name to
its closing brace: 20 lines pass, 21 do not.

```text
long.sh:2 warning long is 21 lines long and has no comment above it: say what it does, its arguments and what it prints or returns (max 20) [function-comment]
```

The comment must be on the lines right above the function, with no blank
line in between. ShellCheck directives (`# shellcheck disable=…`) do not
count as a comment. bashq still reports `sync::all` of `sync.sh` with either
of these above it:

```bash
# Syncs every host.

sync::all() {
```

```bash
# shellcheck disable=SC2120
sync::all() {
```

## What is not reported

- a function of `max` lines or fewer;
- a function with a comment right above it, even above a ShellCheck
  directive:

```bash
# Syncs every host.
# shellcheck disable=SC2120
sync::all() {
```

## Resources

- [Google Shell Style Guide: Function Comments](https://google.github.io/styleguide/shellguide.html#function-comments)
