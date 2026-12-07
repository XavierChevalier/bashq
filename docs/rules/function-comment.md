[Documentation](../README.md) › [Rules](README.md) › `function-comment`

# function-comment

| Reports | Default |
| --- | --- |
| a long function has no comment above it | on, max 20 |

A function longer than the max (default 20 lines) has no comment right
above it. Below 20 lines a good name is often enough; above, a reader needs
to know what the function does, what it takes and what it prints or returns
without reading it all, as
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-comments)
asks.

```text
sync.sh:12 warning sync::all is 32 lines long and has no comment above it: say what it does, its arguments and what it prints or returns (max 20) [function-comment]
```

The comment must be on the lines right above the function, with no blank
line in between. ShellCheck directives (`# shellcheck disable=…`) do not
count as a comment, but a comment above them does.

**Fix it.**

```bash
# Uploads <version> to every host, then switches them to it.
# Arguments: [-n] <version> <host>...; -n prints instead.
# Returns 1 when an upload fails, 2 on bad usage.
deploy::main() {
```
