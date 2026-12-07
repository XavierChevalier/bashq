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

```bash file=release.sh
#!/usr/bin/env bash
set -euo pipefail
echo "releasing $1"
```

```console
$ bashq check --rule file-comment release.sh
release.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]

✗ 1 issue: file-comment 1 (1 file, 0 functions)
$ bash release.sh 1.2.0
releasing 1.2.0
```

## How to fix it

Start the file, after its shebang, with a comment that says what it does,
and how to use it when it takes arguments.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
# Builds the release archive of the app and uploads it.
# Usage: release.sh <version>
set -euo pipefail
echo "releasing $1"
```

```console
$ bashq check --rule file-comment release.sh
✓ No issues (1 file, 0 functions)
$ bash release.sh 1.2.0
releasing 1.2.0
```

## What bashq reports

After the shebang, blank lines and directives (`# shellcheck …`,
`# vim: …`), the first line must be a comment. A file that holds only
directives before its code is reported:

```bash file=directives.sh
#!/usr/bin/env bash

# shellcheck disable=SC2034
# vim: set ft=sh:

# Builds the release archive of the app.
set -euo pipefail
```

```bash file=only-directives.sh
#!/usr/bin/env bash
# shellcheck disable=SC2034
set -euo pipefail
```

```console
$ bashq check --rule file-comment directives.sh
✓ No issues (1 file, 0 functions)
$ bashq check --rule file-comment only-directives.sh
only-directives.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]

✗ 1 issue: file-comment 1 (1 file, 0 functions)
```

A comment further down, after the first command, does not count:

```bash file=late.sh
#!/usr/bin/env bash
set -euo pipefail
# Builds the release archive of the app.
echo "releasing"
```

```console
$ bashq check --rule file-comment late.sh
late.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]

✗ 1 issue: file-comment 1 (1 file, 0 functions)
```

Libraries (files without a shebang) are checked too: they need a
description as much as scripts do.

```bash file=lib.sh
log() { echo "$*" >&2; }
```

```console
$ bashq check --rule file-comment lib.sh
lib.sh:1 warning file does not start with a comment: say what it does, and how to use it [file-comment]

✗ 1 issue: file-comment 1 (1 file, 1 function)
```

## What is not reported

A file whose first comment comes after the shebang, blank lines and
directives, as `directives.sh` above. bashq does not judge what the
comment says.

## Resources

- [Google shell style guide: file header](https://google.github.io/styleguide/shellguide.html#file-header)
