[Documentation](../README.md) › [Rules](README.md) › `file-comment`

# file-comment

| Reports | Default |
| --- | --- |
| a file has no comment at the top saying what it is | on |

A file does not start with a comment saying what it does. After the
shebang, blank lines and directives (`# shellcheck …`, `# vim: …`), the
first line must be a comment.

```text
release.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]
```

A comment further down, after the first command, does not count. Libraries
are checked too: they need a description as much as scripts do.

**Fix it.**

```bash
#!/usr/bin/env bash
# Builds the release archive of the app and uploads it.
# Usage: release.sh <version>
```
