[Documentation](../README.md) › [Rules](README.md) › `identical-operands`

# identical-operands

| Reports | Default |
| --- | --- |
| both sides of an operator are the same | on |

Both sides of an operator are the same: `[[ "$a" == "$a" ]]` is always
true, `(( n - n ))` always 0, `[[ -f $f ]] || [[ -f $f ]]` is one test. One
side is probably a typo. (`[[ $a == $a ]]` is reported too; unquoted, its
right side is a pattern, so it is false when `$a` is `[ab]`.)

```text
backup.sh:9:9 warning both sides of == are the same: one of them is probably a typo [identical-operands]
```

Checked: the binary operators of `[[ ]]`, `[ ]` and `test`; the arithmetic
`-`, `/`, `%`, comparisons, `&&`, `||` and bit operators (not `+` or `*`:
`a * a` is a square); `&&` and `||` between two identical tests. A side
with a command substitution or `$RANDOM` may differ and is not reported.
Two literals (`test yes = yes`) are
[`constant-condition`](constant-condition.md)'s.

**Fix it.** Compare with what was meant: `[[ $a == "$b" ]]`.
