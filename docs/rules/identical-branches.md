[Documentation](../README.md) › [Rules](README.md) › `identical-branches`

# identical-branches

| Reports | Default |
| --- | --- |
| two branches of an if or a case do the same thing | on |

Two branches of an `if` / `elif` / `else` chain, or two items of a `case`,
have the same body. One of them is probably a copy that was never edited,
or the conditions should be merged.

```text
backup.sh:14 warning this branch does the same as an earlier one: merge their conditions [identical-branches]
```

Bodies are compared once printed canonically, so indentation, line breaks
and comments do not matter; quoting does (`echo "$2"` and `echo $2` print
`1  2` differently). The later branch is reported. Empty `case`
items and items that fall through (`;&`, `;;&`) are not compared.

**Fix it.** Merge the conditions (`if a || b; then`) or the patterns
(`start|restart)`), or fix the branch that was meant to differ.
