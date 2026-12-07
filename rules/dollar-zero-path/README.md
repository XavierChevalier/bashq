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

```bash file=project/release.sh
#!/usr/bin/env bash
# Releases the project.

source "$(dirname "$0")/lib/common.sh"
common::hello
```

```bash file=project/lib/common.sh
common::hello() { echo "hello from common"; }
```

```bash file=project/tests/release.test.sh
#!/usr/bin/env bash
source "$(dirname "${BASH_SOURCE[0]}")/../release.sh"
```

Run, the script works; sourced by its test, it loads `tests/lib/common.sh`,
which does not exist:

```console
$ bashq check --rule dollar-zero-path project/release.sh
project/release.sh:4:20 warning dirname "$0" gives the directory of the script bash runs, not of this file: it is wrong when this file is sourced, by a test or another script; use dirname "${BASH_SOURCE[0]}" [dollar-zero-path]

✗ 1 issue: dollar-zero-path 1 (1 file, 0 functions)
$ bash project/release.sh; echo "exit status: $?"
hello from common
exit status: 0
$ bash project/tests/release.test.sh; echo "exit status: $?"
project/tests/../release.sh: line 4: project/tests/lib/common.sh: No such file or directory
project/tests/../release.sh: line 5: common::hello: command not found
exit status: 127
```

Sourced by `bash -c`, `$0` is `bash`, and its directory is the current one:

```bash file=project/lib/dir.sh
echo "$0 -> $(dirname "$0")"
```

```console
$ bash -c 'source project/lib/dir.sh'
bash -> .
```

## How to fix it

Put `${BASH_SOURCE[0]}` in place of `$0` (bash 3.0 and later). In a
function too, it is the file that defines the function.

### Compliant solution

```bash file=project/release.sh
#!/usr/bin/env bash
# Releases the project.

source "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"
common::hello
```

```console
$ bashq check --rule dollar-zero-path project/release.sh
✓ No issues (1 file, 0 functions)
$ bash project/release.sh; echo "exit status: $?"
hello from common
exit status: 0
$ bash project/tests/release.test.sh; echo "exit status: $?"
hello from common
exit status: 0
```

In a function, `${BASH_SOURCE[0]}` is the file that defines it, and `$0`
the script that runs:

```bash file=project/lib/where.sh
where() { echo "${BASH_SOURCE[0]##*/} \$0=${0##*/}"; }
```

```bash file=project/main.sh
#!/usr/bin/env bash
source "${BASH_SOURCE[0]%/*}/lib/where.sh"
where
```

```console
$ bash project/main.sh
where.sh $0=main.sh
```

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

The test on `BASH_SOURCE` tells a run from a source:

```bash file=project/both.sh
#!/usr/bin/env bash
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  cd "$(dirname "$0")" && echo "run"
else
  echo "sourced"
fi
```

```console
$ bashq check --rule dollar-zero-path project/both.sh
✓ No issues (1 file, 0 functions)
$ bash project/both.sh
run
$ bash -c 'source project/both.sh'
sourced
```

In single quotes, `$0` is the first argument after `bash -c`'s code:

```bash file=project/each.sh
#!/usr/bin/env bash
bash -c 'echo "dir: $(dirname "$0")"' /srv/app/run.sh
```

```console
$ bashq check --rule dollar-zero-path project/each.sh
✓ No issues (1 file, 0 functions)
$ bash project/each.sh
dir: /srv/app
```

`dash`, which runs `#!/bin/sh` on Debian and Ubuntu, has no `BASH_SOURCE`:

```console requires=dash
$ dash -c 'echo "[${BASH_SOURCE}]"'
[]
```

## Resources

- [Bash manual: Bash Variables, `BASH_SOURCE`](https://www.gnu.org/software/bash/manual/bash.html#index-BASH_005fSOURCE)
- [Bash manual: Special Parameters, `$0`](https://www.gnu.org/software/bash/manual/bash.html#index-0)
