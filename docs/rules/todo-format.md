[Documentation](../README.md) › [Rules](README.md) › `todo-format`

# todo-format

| Reports | Default |
| --- | --- |
| a TODO without an owner: TODO(name) | on, pattern, note |

A `TODO`, `FIXME`, `XXX` or `HACK` comment does not follow the convention:
by default `^(TODO|FIXME|XXX|HACK)\([^)]+\):`, the marker followed by its
owner, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#todo-comments):
`TODO(alice): retry on timeout`. A marker nobody owns stays forever.

```text
release.sh:27:5 note TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]
```

The pattern is matched from the marker, which may be anywhere in the
comment. Each comment is reported once. Set another convention, such as
an issue number, with `pattern`:

```yaml
rules:
  todo-format:
    pattern: '^(TODO|FIXME) #[0-9]+:'   # TODO #123: …
```

[`todo-comment`](todo-comment.md) reports every marker, owned or not.

**Fix it.** Name the owner, or the issue that tracks the work.
