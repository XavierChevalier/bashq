[Documentation](../README.md) › [Rules](README.md) › `loop-runs-once`

# loop-runs-once

| Reports | Default |
| --- | --- |
| a loop always stops in its first iteration | on |

A `for`, `while` or `until` loop whose body ends with `break`, `return` or
`exit`, outside any `if`: it never reaches a second iteration.

```text
find.sh:4:1 warning loop always stops in its first iteration: remove the loop, or the break at its end [loop-runs-once]
```

A loop with a `continue` anywhere in its body is not reported: the
`continue` can skip the end (the first file that matches,
`[[ -f $f ]] || continue; …; break`).

**Fix it.** If the loop is a way to jump forward with `break` (a
"one-time loop"), write a function and `return` from it. If only the first
item matters, take it directly: `read -r first < file`, `set -- *.log`.
