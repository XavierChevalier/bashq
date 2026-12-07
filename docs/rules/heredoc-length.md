[Documentation](../README.md) › [Rules](README.md) › `heredoc-length`

# heredoc-length

| Reports | Default |
| --- | --- |
| a heredoc is too long: make it a template file | on, max 50 |

The body of a heredoc is longer than the max (default 50 lines). The
finding is on the `<<`. A heredoc an interpreter reads as its program is
[`embedded-program-length`](embedded-program-length.md)'s, not this rule's.
A here-string (`<<<`) is not a heredoc.

```text
render.sh:22:7 warning heredoc is 80 lines long: move it to a template file (max 50) [heredoc-length]
```

**Fix it.** Move the text to a template file next to the script, and fill
it with `envsubst` or `sed`.
