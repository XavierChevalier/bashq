[Documentation](../../docs/README.md) › [Rules](../README.md) › `file-comment`

# file-comment

| Reports | Default |
| --- | --- |
| a file has no comment at the top saying what it is | on |

## Why is this an issue?

A file does not start with a comment saying what it does. A reader who
opens it, or lists the scripts of a project, has to read the code to learn
what it is for and how to run it. It is a convention: bash ignores
comments, and the file runs the same with or without one.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
echo "releasing $1"
```

bashq reports it, here in `release.sh`:

```text
release.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]
```

## How to fix it

Start the file, after its shebang, with a comment that says what it does,
and how to use it when it takes arguments. The script runs the same: both
versions print `releasing 1.2.0` when given `1.2.0`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Builds the release archive of the app and uploads it.
# Usage: release.sh <version>
set -euo pipefail
echo "releasing $1"
```

## What bashq reports

After the shebang, blank lines and directives (`# shellcheck …`,
`# vim: …`), the first line must be a comment. This file passes:

```bash
#!/usr/bin/env bash

# shellcheck disable=SC2034
# vim: set ft=sh:

# Builds the release archive of the app.
set -euo pipefail
```

A file that holds only directives before its code is reported:

```bash
#!/usr/bin/env bash
# shellcheck disable=SC2034
set -euo pipefail
```

A comment further down, after the first command, does not count: this
file is reported too.

```bash
#!/usr/bin/env bash
set -euo pipefail
# Builds the release archive of the app.
echo "releasing"
```

Libraries (files without a shebang) are checked too: they need a
description as much as scripts do. This one is reported:

```bash
log() { echo "$*" >&2; }
```

## What is not reported

A file whose first comment comes after the shebang, blank lines and
directives, as the first file of the section above. bashq does not judge
what the comment says.

## Resources

- [Google shell style guide: file header](https://google.github.io/styleguide/shellguide.html#file-header)
