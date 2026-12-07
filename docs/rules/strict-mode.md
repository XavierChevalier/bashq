[Documentation](../README.md) › [Rules](README.md) › `strict-mode`

# strict-mode

| Reports | Default |
| --- | --- |
| a script does not set -euo pipefail | on |

A script does not stop on errors: it does not turn on `errexit`
(`set -e`), `nounset` (`set -u`) and, in bash, ksh and zsh, `pipefail`.
Without them a failed command, an unset variable or a failure on the left
of a pipe goes unnoticed, and the script carries on with what is left.

```text
backup.sh:1 warning script does not set nounset, pipefail: an error does not stop it; start it with set -euo pipefail [strict-mode]
```

A script is a file with a shebang (`#!`). A file without one is a library,
sourced by scripts whose options it inherits, and is not checked. The
options count when the shebang passes them (`#!/bin/bash -eu`,
`#!/usr/bin/env -S bash -euo pipefail`; they apply only when the script
runs as a program, `./backup.sh`: `bash backup.sh` reads the shebang as a
comment) or when a `set` at the top level of the file turns them on, in
any spelling: `set -euo pipefail`,
`set -e -u -o pipefail`, `set -o errexit -o nounset`, over one or several
lines. A later `set +u` turns one off again. A `set` inside a function
(`main`) does not count: bashq cannot tell whether it runs first.

**Fix it.** Put `set -euo pipefail` (`set -eu` in sh) right after the
shebang.
