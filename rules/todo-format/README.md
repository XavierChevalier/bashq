[Documentation](../../docs/README.md) › [Rules](../README.md) › `todo-format`

# todo-format

| Reports | Default |
| --- | --- |
| a TODO without an owner: TODO(name) | on, pattern, note |

## Why is this an issue?

A `TODO`, `FIXME`, `XXX` or `HACK` comment does not say who owns it. A
marker nobody owns stays forever: nobody knows whom to ask what is left to
do, nor whether it still matters. It is a convention: bash ignores
comments. The default asks for the marker followed by its owner, as in
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#todo-comments):
`TODO(alice): retry on timeout`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Uploads the release.
upload() {
  # TODO retry on timeout
  curl -fsS -T "$1" https://example.invalid/
}
```

bashq reports the marker, here in `release.sh`:

```text
release.sh:4:3 note TODO comment does not match ^(TODO|FIXME|XXX|HACK)\([^)]+\): (say who owns it, TODO(name): …) [todo-format]
```

## How to fix it

Name the owner, or the issue that tracks the work (see `pattern` below).

### Compliant solution

```bash
#!/usr/bin/env bash
# Uploads the release.
upload() {
  # TODO(alice): retry on timeout
  curl -fsS -T "$1" https://example.invalid/
}
```

## What bashq reports

Each of the four markers needs an owner: `# FIXME: handle errors` is
reported, `# FIXME(bob): handle errors` is not, and the same for `TODO`,
`XXX` and `HACK`.

The pattern is matched from the marker, which may be anywhere in the
comment, a comment at the end of a line included. In the script below,
the `FIXME` of line 3 is reported, at its comment (column 9), and the
owned `TODO` of line 2 is not:

```bash
#!/usr/bin/env bash
# Says hi. TODO(alice): say it louder
echo hi # quietly for now, FIXME: say it louder
```

Each comment is reported once, at its first marker that does not match:
the comment below gets one `TODO` finding, and none for its `FIXME`.

```bash
#!/usr/bin/env bash
# Says hi.
# TODO and FIXME: both unowned
echo hi
```

Set another convention, such as an issue number, with `pattern`. It then
replaces the default: an owner alone no longer passes.

```yaml
rules:
  todo-format:
    pattern: '^(TODO|FIXME) #[0-9]+:'   # TODO #123: …
```

With it, `# TODO #123: say it louder` passes, and the compliant solution
above is reported:

```text
release.sh:4:3 note TODO comment does not match ^(TODO|FIXME) #[0-9]+: (say who owns it, TODO(name): …) [todo-format]
```

## What is not reported

A marker that matches the pattern, and a comment with no marker.
[`todo-comment`](../todo-comment/README.md), off by default, reports every marker,
owned or not.

## Resources

- [Google shell style guide: TODO comments](https://google.github.io/styleguide/shellguide.html#todo-comments)
