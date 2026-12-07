[Documentation](../README.md) › [Rules](README.md) › `constant-naming`

# constant-naming

| Reports | Default |
| --- | --- |
| a readonly or exported name does not follow the naming convention | on, pattern |

A constant or an environment variable has a name that does not match the
convention: by default `^[A-Z_][A-Z0-9_]*$`, uppercase words separated by
`_`. A constant is a name declared with `readonly` or `export`, or with
`declare -r` / `declare -x` outside functions (or with `-g` inside one).

```text
release.sh:5:10 warning constant name releases does not match ^[A-Z_][A-Z0-9_]*$ [constant-naming]
```

`local -r` declares a local constant, checked by
[`variable-naming`](variable-naming.md). `export -f` and `readonly -f` name
functions, and `declare -n` a reference: none of them is checked.

**Fix it.** Rename it in uppercase: `readonly RELEASES=/srv/app/releases`.
