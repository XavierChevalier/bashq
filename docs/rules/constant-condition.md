[Documentation](../README.md) › [Rules](README.md) › `constant-condition`

# constant-condition

| Reports | Default |
| --- | --- |
| a condition is always true or always false | on |

A condition made only of literals, whose answer never changes:
`[[ yes ]]`, `[[ -n x ]]`, `[[ 1 -eq 1 ]]`, `[ a = b ]`, `(( 2 > 1 ))`,
`if true`, `if false`, and loops that never run (`while false`,
`until true`, `while (( 0 ))`).

```text
backup.sh:3:4 warning this condition is made of literals: its answer never changes [constant-condition]
```

Often a leftover of a configure-time substitution (`if test "no" = yes`), or
a variable whose `$` was forgotten (`[[ -n name ]]`). Not reported: loops
that never end (`while true`, `until false`, `while (( 1 ))`), which are
[`unbounded-loop`](unbounded-loop.md)'s; the words `true` and `false` alone in
a test, which are [`boolean-literal`](boolean-literal.md)'s; file tests
(`[ -d /tmp ]`), which read the disk; a literal next to an expansion
(`[[ -n "$x " ]]`), which is ShellCheck's SC2157.

**Fix it.** Remove the dead branch, or test the variable that was meant
(`[[ -n $name ]]`).
