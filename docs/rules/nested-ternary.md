[Documentation](../README.md) › [Rules](README.md) › `nested-ternary`

# nested-ternary

| Reports | Default |
| --- | --- |
| a ?: inside a ?: | on |

A `?:` sits inside another one, in its condition or in either of its
values: `(( x = a ? b ? 1 : 2 : 3 ))`, `$(( a ? 1 : b ? 2 : 3 ))`. Each
inner `?:` is reported once.

```text
calc.sh:8:15 warning nested ?: operators: use an if [nested-ternary]
```

**Fix it.** Use an `if` / `elif`, or a `case`.
