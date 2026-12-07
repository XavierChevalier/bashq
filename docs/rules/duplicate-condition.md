[Documentation](../README.md) › [Rules](README.md) › `duplicate-condition`

# duplicate-condition

| Reports | Default |
| --- | --- |
| an if and elif chain tests the same condition twice | on |

An `elif` tests a condition already tested earlier in the same chain: its
branch never runs.

```text
backup.sh:20 warning this condition was already tested earlier in the chain: its branch never runs [duplicate-condition]
```

Only conditions made of tests count: `[[ … ]]`, `[ … ]`, `test`, `(( … ))`,
joined with `&&`, `||` and `!`, with no `$( … )`, `$RANDOM` or assignment.
A command (`read`, `shift`, a function) may answer differently the second
time, and is not reported. The same pattern twice in a `case` is
ShellCheck's (SC2221, SC2222).

**Fix it.** Test what the branch was meant to test, or delete it.
