[Documentation](../README.md) › [Rules](README.md) › `infinite-recursion`

# infinite-recursion

| Reports | Default |
| --- | --- |
| a function calls itself with no condition | on, error |

A function calls itself as one of its statements, not inside an `if`, a
`case`, a loop or a `&&` / `||` list, and no `return`, `exit` or `exec`
comes before the call: every call makes another one, until bash runs out of
stack. The severity is `error`.

```text
backup.sh:5:3 error retry calls itself on every path: it never stops; return before the call when the work is done [infinite-recursion]
```

A guard before the call, even a conditional one
(`[[ $1 -le 0 ]] && return`), makes the recursion bounded and is not
reported, nor is a call in the background.

**Fix it.** Return before the call when the work is done, or write a loop.
