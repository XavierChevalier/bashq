[Documentation](../README.md) › [Rules](README.md) › `loop-variable-modified`

# loop-variable-modified

| Reports | Default |
| --- | --- |
| a for loop variable is assigned in the loop | on |

The variable of a `for` loop is assigned inside the loop: the next
iteration overwrites it, and a reader no longer knows which value the body
works on.

```text
backup.sh:22:3 warning f is the loop variable and is assigned in the loop: use another variable [loop-variable-modified]
```

Every assignment counts: plain, arithmetic (`(( x++ ))`), `read x`, a
nested `for x`, and a `local x` in the loop: it is not a new variable, the
loop assigns that same local on the next iteration, and a bare `local x`
empties `x` the first time. Not reported: an assignment in a subshell, and
the counter of a C-style loop (`for ((i = 0; …; i++))`), which is the
loop's own.

**Fix it.** `name=${f%.txt}` instead of `f=${f%.txt}`.
