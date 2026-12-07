[Documentation](../README.md) › [Rules](README.md) › `function-naming`

# function-naming

| Reports | Default |
| --- | --- |
| a function name does not follow the naming convention | on, pattern |

A function name does not match the convention: by default,
`^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$`, lowercase words separated by
`_`, with optional `::` namespaces, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-names).

```text
lib.sh:3 warning function name fetchAll does not match ^[a-z_][a-z0-9_]*(::[a-z_][a-z0-9_]*)*$ [function-naming]
```

Set your own convention with `pattern`, a [Go regular
expression](https://pkg.go.dev/regexp/syntax) the whole name must match:

```yaml
rules:
  function-naming:
    pattern: '^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$'   # lib.fetch_all
```
