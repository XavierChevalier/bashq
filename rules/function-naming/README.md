[Documentation](../../docs/README.md) › [Rules](../README.md) › `function-naming`

# function-naming

| Reports | Default |
| --- | --- |
| a function name does not follow the naming convention | on, pattern |

## Why is this an issue?

A function name does not match the convention: by default,
`^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$`, lowercase words separated by
`_`, with optional `::` namespaces, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-names).
The rule makes no claim about bash, which runs `fetchAll` as well as
`fetch_all`: one convention across the scripts lets a reader tell a
function from a command or a variable, and find it.

### Noncompliant code example

```bash
#!/usr/bin/env bash

fetchAll() {
  echo "fetched"
}
```

```text
lib.sh:3 warning function name fetchAll does not match ^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$ [function-naming]
```

bashq reports `fetchAll`; bash still calls it all the same, and it prints
`fetched`.

## How to fix it

Rename the function, and its calls, to lowercase words separated by `_`,
with a `::` namespace when it belongs to a library.

### Compliant solution

```bash
#!/usr/bin/env bash

fetch_all() {
  echo "fetched"
}
lib::fetch_all() {
  echo "fetched"
}
```

bashq reports neither name.

## What bashq reports

Every function whose whole name does not match `pattern`. Set your own
convention with `pattern`, a [Go regular
expression](https://pkg.go.dev/regexp/syntax) the whole name must match,
in the closest `.bashq.yaml` or the file given with `--config`:

```yaml
rules:
  function-naming:
    pattern: '^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$'   # lib.fetch_all
```

With it, `lib.fetch_all` follows the convention and `lib::fetch_all` does
not:

```bash
#!/usr/bin/env bash
lib.fetch_all() {
  echo "fetched"
}
lib::fetch_all() {
  echo "fetched"
}
```

```text
lib.sh:5 warning function name lib::fetch_all does not match ^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$ [function-naming]
```

## Resources

- [Google Shell Style Guide: Function Names](https://google.github.io/styleguide/shellguide.html#function-names)
- [Go regular expression syntax](https://pkg.go.dev/regexp/syntax)
