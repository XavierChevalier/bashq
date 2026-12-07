[Documentation](../README.md) › [Rules](README.md) › `arithmetic-errexit`

# arithmetic-errexit

| Reports | Default |
| --- | --- |
| (( … )) stops a set -e script when its value is 0 | on, error |

In a script with `set -e` (from a top-level `set` or the shebang), an
arithmetic command whose value can be 0: `(( i++ ))` when `i` is 0,
`(( n = 0 ))`, `(( total - 1 ))`, `let count--`. A value of 0 is a status
of 1, and `set -e` stops the script there, typically on the first
iteration of a counter. The severity is `error`.

```text
backup.sh:12:3 error this arithmetic command fails when its value is 0, and set -e stops the script: write i=$((i + 1)), or add || true [arithmetic-errexit]
```

Not reported: comparisons and logical tests written as statements
(`(( a < b ))`, `(( !done ))`), which are asserts, stopping is what they
mean; pre-increments (`(( ++i ))`, 0 only when `i` was -1); a non-zero
number; commands in a condition or a list (`(( i++ )) || true`); scripts
without `set -e`, or that turn it off again (`set +e`).

**Fix it.** `i=$((i + 1))`, or `(( ++i ))` for a counter that starts at 0.
