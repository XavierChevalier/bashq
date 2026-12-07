[Documentation](../README.md) › [Rules](README.md) › `case-too-many-branches`

# case-too-many-branches

| Reports | Default |
| --- | --- |
| a case has too many branches | on, max 30 |

A `case` has more branches than the max (default 30, SonarQube's). One
branch is one pattern list: `a|b|c)` is one branch.

```text
cli.sh:40:3 warning case has 34 branches (max 30) [case-too-many-branches]
```

**Fix it.** Dispatch to functions named after the values (`"cmd::$1"`
after checking `declare -F "cmd::$1"`), or split the values into groups,
each handled by a `case` in its own function.
