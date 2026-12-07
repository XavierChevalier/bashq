[Documentation](../README.md) › [Rules](README.md) › `todo-comment`

# todo-comment

| Reports | Default |
| --- | --- |
| a TODO, FIXME, XXX or HACK comment | off, note |

A comment holds `TODO`, `FIXME`, `XXX` or `HACK`, as a word. Off by
default, with severity `note`: turn it on to see the work left, or to
forbid new markers with a baseline.

```yaml
rules:
  todo-comment: {enabled: true}
```

**Fix it.** Do the work, or open an issue and link it from the comment.
