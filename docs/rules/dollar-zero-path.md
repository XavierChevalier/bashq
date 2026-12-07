[Documentation](../README.md) › [Rules](README.md) › `dollar-zero-path`

# dollar-zero-path

| Reports | Default |
| --- | --- |
| the script's directory taken from $0, wrong when the file is sourced | on |

The code finds its own directory from `$0`. `$0` is the name of the script
bash runs, not of the file the code is in. In a file that is sourced, a
library or a script that a test loads with `source`, `$0` is the script
that sourced it, or `bash`: `dirname "$0"` is another directory, and the
files the code loads from there are not found. `${BASH_SOURCE[0]}` names
the file the code is in, whether it is run or sourced.

```text
release.sh:4:20 warning dirname "$0" gives the directory of the script bash runs, not of this file: it is wrong when this file is sourced, by a test or another script; use dirname "${BASH_SOURCE[0]}" [dollar-zero-path]
```

Reported, one finding per `$0`, on the `$0`:

- `$0` given to `dirname`, `realpath` or `readlink` (also `grealpath`,
  `greadlink`), in any form: `dirname "$0"`, `dirname -- $0`,
  `readlink -f "${0}"`. `cd "$(dirname "$0")"` and
  `"$(cd "$(dirname "$0")" && pwd)"` are reported once;
- `${0%/*}`, quoted or not.

Not reported:

- `$0` as the name of the program: messages (`echo "usage: $0 <host>"`),
  `basename "$0"`, `${0##*/}`, a file named after it (`"$0.lock"`);
- `$0` as the script itself: `exec "$0" "$@"`, `bash "$0"`, `sudo "$0"`,
  `source "$0"`, `tail -n +5 "$0"`;
- the fallback `${BASH_SOURCE[0]:-$0}`, and a `$0` under a condition on
  `BASH_SOURCE`, `BASH_VERSION` or `ZSH_VERSION`, in an `if` or after `&&`
  or `||`: there `$0` is chosen for a script run directly
  (`[[ ${BASH_SOURCE[0]} == "$0" ]] && cd "$(dirname "$0")"`) or for another
  shell;
- `$0` in a heredoc body (a generated script, a bashx `mock` or
  `test::cases` table) or in single quotes (`bash -c '… "$0"' "$f"`);
- a file whose shebang runs another shell than bash (`#!/bin/sh`): `dash`
  has no `BASH_SOURCE`.

A `$0` first copied into a variable (`self=$0`) is not followed.

**Fix it.** Put `${BASH_SOURCE[0]}` in place of `$0` (bash 3.0 and later).
In a function too, it is the file that defines the function.

```bash
# before
source "$(dirname "$0")/lib/common.sh"
# after
source "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"
```
