[Documentation](../README.md) › [Rules](README.md) › `empty-block`

# empty-block

| Reports | Default |
| --- | --- |
| a then, else, loop body or case branch does nothing | on |

A `then`, `elif … then`, `else`, a loop body, or the last branch of a
`case` holds only `:` or `true`.

```text
check.sh:12:7 warning then does nothing: remove it, or invert the condition [empty-block]
```

A comment in the block says the emptiness is deliberate, and the block is
not reported:

```bash
if [[ -f $lock ]]; then
  : # another run holds the lock: nothing to do
fi
```

An empty `case` branch other than the last one is not reported: it keeps
its values out of the branches after it (`-v) ;;` before `*) usage ;;`).

**Fix it.** For `if a; then :; else b; fi`, write `if ! a; then b; fi`.
Remove an empty `else` or last `case` branch.
