[Documentation](../README.md) › [Rules](README.md) › `collapsible-if`

# collapsible-if

| Reports | Default |
| --- | --- |
| an if holds only another if: join their conditions | on, note |

An `if` with no `elif` or `else` holds only another `if` with no `elif` or
`else`. One `if` with both conditions says the same with one level of
nesting less, which is also one point of cognitive complexity less.

```text
backup.sh:30 note this if only holds another if: join their conditions with && [collapsible-if]
```

**Fix it.** `if a && b; then …; fi`.
