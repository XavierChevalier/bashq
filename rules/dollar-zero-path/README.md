[Documentation](../../docs/README.md) › [Rules](../README.md) › `dollar-zero-path`

# dollar-zero-path

| Reports | Default |
| --- | --- |
| the script's directory taken from $0, wrong when the file is sourced | on |

## Why is this an issue?

The code finds its own directory from `$0`. `$0` is the name of the script
bash runs, not of the file the code is in. In a file that is sourced, a
library or a script that a test loads with `source`, `$0` is the script
that sourced it, or `bash`: `dirname "$0"` is another directory, and the
files the code loads from there are not found. `${BASH_SOURCE[0]}` names
the file the code is in, whether it is run or sourced.

### Noncompliant code example

`project/release.sh`:

```bash
#!/usr/bin/env bash
# Releases the project.

source "$(dirname "$0")/lib/common.sh"
common::hello
```

`project/lib/common.sh` defines `common::hello`, and
`project/tests/release.test.sh` sources the script:

```bash
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/../release.sh"
```

Run, the script works. Sourced by its test, `$0` is the test, so the script
loads `tests/lib/common.sh`, which does not exist, then fails on
`common::hello: command not found`, status 127.

```text
project/release.sh:4:20 warning dirname "$0" gives the directory of the script bash runs, not of this file: it is wrong when this file is sourced, by a test or another script; use dirname "${BASH_SOURCE[0]}" [dollar-zero-path]
```

Sourced by `bash -c`, `$0` is `bash`, and `dirname "$0"` is `.`, the
current directory.

## How to fix it

Put `${BASH_SOURCE[0]}` in place of `$0` (bash 3.0 and later). In a
function too, it is the file that defines the function.

### Compliant solution

```bash
#!/usr/bin/env bash
# Releases the project.

source "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"
common::hello
```

Run or sourced by its test, the script loads `lib/common.sh` and says
hello.

In a function, `${BASH_SOURCE[0]}` is the file that defines it, and `$0`
the script that runs: a function of `lib/where.sh` called by `main.sh`
finds `where.sh` in `${BASH_SOURCE[0]}` and `main.sh` in `$0`.

## What bashq reports

One finding per `$0`, on the `$0`:

- `$0` given to `dirname`, `realpath` or `readlink` (also `grealpath`,
  `greadlink`), in any form: `dirname "$0"`, `dirname -- $0`,
  `readlink -f "${0}"`. `cd "$(dirname "$0")"` and
  `"$(cd "$(dirname "$0")" && pwd)"` are reported once;
- `${0%/*}`, quoted or not.

## What is not reported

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

The test on `BASH_SOURCE` tells a run from a source: this script prints
`run` when bash runs it, and `sourced` when it is sourced.

```bash
#!/usr/bin/env bash
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  cd "$(dirname "$0")" && echo "run"
else
  echo "sourced"
fi
```

In single quotes, `$0` is the first argument after `bash -c`'s code: this
prints `dir: /srv/app`.

```bash
#!/usr/bin/env bash
bash -c 'echo "dir: $(dirname "$0")"' /srv/app/run.sh
```

`dash`, which runs `#!/bin/sh` on Debian and Ubuntu, has no `BASH_SOURCE`:
it expands to nothing there.

## Resources

- [Bash manual: Bash Variables, `BASH_SOURCE`](https://www.gnu.org/software/bash/manual/bash.html#index-BASH_005fSOURCE)
- [Bash manual: Special Parameters, `$0`](https://www.gnu.org/software/bash/manual/bash.html#index-0)
