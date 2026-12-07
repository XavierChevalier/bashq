[Documentation](../README.md) › [Rules](README.md) › `inverted-condition`

# inverted-condition

| Reports | Default |
| --- | --- |
| a negated comparison that has an opposite operator | on, note |

A negated comparison that has an opposite operator: `! [[ a != b ]]` is
`[[ a == b ]]`, `[[ ! $n -lt 3 ]]` is `[[ $n -ge 3 ]]`, `! (( a < b ))` is
`(( a >= b ))`. They give the same answer on numbers and strings; on a
value that is not a number (`1.5`), bash prints an error and fails, and the
`!` turns that failure into a success, while the opposite operator fails.

```text
backup.sh:18:4 note negated comparison: use -gt instead of the ! [inverted-condition]
```

Not reported: negated file tests (`! [[ -f $f ]]`, no opposite operator),
negated `&&` and `||`, string `<` and `>` in `[[ ]]` (no `>=`), and negated
commands.

**Fix it.** Use the opposite operator and drop the `!`.
