[Documentation](../README.md) › [Rules](README.md) › `condition-complexity`

# condition-complexity

| Reports | Default |
| --- | --- |
| a condition chains too many && and \|\| | on, max 3 |

A condition holds more `&&` and `||` than the max (default 3, SonarQube's).

```text
check.sh:31:5 warning condition has 5 logical operators (max 3) [condition-complexity]
```

What counts as one condition:

- the condition of an `if`, `elif`, `while` or `until`: the `&&` and `||`
  between its commands, plus those inside its `[[ … ]]`, `(( … ))` and
  `[ … -a … -o … ]`. `if [[ a && b ]] && c; then` has 2;
- every other `[[ … ]]` and `(( … ))`, on its own.

A chain of commands outside a condition, `mkdir -p d && cd d && make`, is
not a condition: it runs steps, and the cognitive complexity counts it.

`condition-complexity` is a measure rule: a baseline row holds the most
operators tolerated in one condition of the function.

**Fix it.** Name the parts: `local is_release=false; [[ … ]] && is_release=true`,
or move the test into a function, `if is_deployable "$host"; then`.
