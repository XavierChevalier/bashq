[Documentation](../README.md) › [Rules](README.md) › `case-branch-length`

# case-branch-length

| Reports | Default |
| --- | --- |
| a branch of a case is too long | on, max 10 |

A branch of a `case` is longer than the max (default 10 lines), from its
pattern to its `;;` (or to its last command when it has none).

```text
cli.sh:52:3 warning case branch deploy) is 18 lines long (max 10) [case-branch-length]
```

**Fix it.** Move the body of the branch to a function, so that the `case`
reads as a table of what each value does: `deploy) cmd::deploy "$@" ;;`.
