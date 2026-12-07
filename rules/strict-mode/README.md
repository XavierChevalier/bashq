[Documentation](../../docs/README.md) › [Rules](../README.md) › `strict-mode`

# strict-mode

| Reports | Default |
| --- | --- |
| a script does not set -euo pipefail | on |

## Why is this an issue?

A script does not stop on errors: it does not turn on `errexit`
(`set -e`), `nounset` (`set -u`) and, in bash, ksh and zsh, `pipefail`.
Without them a failed command, an unset variable or a failure on the left
of a pipe goes unnoticed, and the script carries on with what is left.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
set -e
cat "$1" | gzip >backup.gz
echo "saved to ${target_dir}/backup.gz"
```

The file to back up does not exist, and `target_dir` is not set: the script
says it saved the backup, to `/`, and exits with 0.

```console
$ bashq check --rule strict-mode backup.sh
backup.sh:1 warning script does not set nounset, pipefail: an error does not stop it; start it with set -euo pipefail [strict-mode]

✗ 1 issue: strict-mode 1 (1 file, 0 functions)
$ bash backup.sh missing.txt 2>/dev/null; echo "exit status: $?"
saved to /backup.gz
exit status: 0
```

Each option stops one kind of failure:

```console
$ bash -c 'false; echo carried on'; echo "exit status: $?"
carried on
exit status: 0
$ bash -c 'set -e; false; echo carried on'; echo "exit status: $?"
exit status: 1
$ bash -c 'echo "rm -rf ${dir}/"'
rm -rf /
$ bash -c 'set -u; echo "rm -rf ${dir}/"; echo carried on'
…dir: unbound variable
$ bash -c 'set -eu; false | cat; echo carried on'; echo "exit status: $?"
carried on
exit status: 0
$ bash -c 'set -euo pipefail; false | cat; echo carried on'; echo "exit status: $?"
exit status: 1
```

## How to fix it

Put `set -euo pipefail` (`set -eu` in sh) right after the shebang.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
set -euo pipefail
cat "$1" | gzip >backup.gz
echo "saved to ${target_dir}/backup.gz"
```

The script stops at the missing file, and, given a file, at the unset
variable, without claiming it saved anything:

```console
$ bashq check --rule strict-mode backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh missing.txt 2>/dev/null; echo "exit status: $?"
exit status: 1
$ echo data >data.txt
$ bash backup.sh data.txt || echo "the backup failed"
…target_dir: unbound variable
the backup failed
```

## What bashq reports

A script is a file with a shebang (`#!`). The options count when the
shebang passes them (`#!/bin/bash -eu`, `#!/usr/bin/env -S bash -euo
pipefail`) or when a `set` at the top level of the file turns them on, in
any spelling: `set -euo pipefail`, `set -e -u -o pipefail`,
`set -o errexit -o nounset`, over one or several lines.

```bash file=spelling.sh
#!/usr/bin/env bash
set -o errexit -o nounset
set -o pipefail
shopt -po errexit nounset pipefail
```

```console
$ bashq check --rule strict-mode spelling.sh
✓ No issues (1 file, 0 functions)
$ bash spelling.sh
set -o errexit
set -o nounset
set -o pipefail
$ sed -i '2,3d; 1a set -e -u -o pipefail' spelling.sh && bashq check --rule strict-mode spelling.sh && bash spelling.sh
✓ No issues (1 file, 0 functions)
set -o errexit
set -o nounset
set -o pipefail
$ sed -i '2s/.*/set -euo pipefail/' spelling.sh && bashq check --rule strict-mode spelling.sh && bash spelling.sh
✓ No issues (1 file, 0 functions)
set -o errexit
set -o nounset
set -o pipefail
```

Options on the shebang apply only when the script runs as a program,
`./shebang.sh`: `bash shebang.sh` reads the shebang as a comment.

```bash file=shebang.sh mode=755
#!/bin/bash -eu
set -o pipefail
false
echo carried on
```

```console
$ bashq check --rule strict-mode shebang.sh
✓ No issues (1 file, 0 functions)
$ ./shebang.sh; echo "exit status: $?"
exit status: 1
$ bash shebang.sh; echo "exit status: $?"
carried on
exit status: 0
```

`env -S` passes several options on the shebang:

```bash file=env.sh mode=755
#!/usr/bin/env -S bash -euo pipefail
shopt -po errexit nounset pipefail
```

```console
$ bashq check --rule strict-mode env.sh
✓ No issues (1 file, 0 functions)
$ ./env.sh
set -o errexit
set -o nounset
set -o pipefail
```

A later `set +u` turns one off again:

```bash file=later.sh
#!/usr/bin/env bash
set -euo pipefail
set +u
echo "[${nope}]"
```

```console
$ bashq check --rule strict-mode later.sh
later.sh:1 warning script does not set nounset: an error does not stop it; start it with set -euo pipefail [strict-mode]

✗ 1 issue: strict-mode 1 (1 file, 0 functions)
$ bash later.sh; echo "exit status: $?"
[]
exit status: 0
```

A `set` inside a function (`main`) does not count: bashq cannot tell
whether it runs first, and what runs before it is not covered.

```bash file=main.sh
#!/usr/bin/env bash
main() {
  set -euo pipefail
  false
  echo "main carried on"
}
false
echo "top level carried on"
main
```

```console
$ bashq check --rule strict-mode main.sh
main.sh:1 warning script does not set errexit, nounset, pipefail: an error does not stop it; start it with set -euo pipefail [strict-mode]

✗ 1 issue: strict-mode 1 (1 file, 1 function)
$ bash main.sh; echo "exit status: $?"
top level carried on
exit status: 1
```

## What is not reported

- a file without a shebang: it is a library, sourced by scripts whose
  options it inherits;
- `pipefail` in sh: `set -eu` is enough there (dash 0.5.12 rejects
  `set -o pipefail`; newer dash accepts it).

```bash file=lib.sh
lib::load() {
  false
  echo "lib carried on"
}
```

```console
$ bashq check --rule strict-mode lib.sh
✓ No issues (1 file, 1 function)
$ bash -c 'set -euo pipefail; source lib.sh; lib::load; echo after'; echo "exit status: $?"
exit status: 1
```

```bash file=run.sh
#!/bin/sh
set -eu
false
echo carried on
```

```console
$ bashq check --rule strict-mode run.sh
✓ No issues (1 file, 0 functions)
```

```console requires=dash
$ dash run.sh; echo "exit status: $?"
exit status: 1
```

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
- [Google Shell Style Guide](https://google.github.io/styleguide/shellguide.html)
