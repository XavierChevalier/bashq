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

```bash
#!/usr/bin/env bash
set -e
cat "$1" | gzip >backup.gz
echo "saved to ${target_dir}/backup.gz"
```

Run as `bash backup.sh missing.txt`, with `target_dir` not set: `cat` fails,
but on the left of a pipe, so `set -e` does not see it; `${target_dir}`
expands to nothing. The script prints `saved to /backup.gz` and exits with 0.

```text
backup.sh:1 warning script does not set nounset, pipefail: an error does not stop it; start it with set -euo pipefail [strict-mode]
```

Each option stops one kind of failure:

- without `errexit`, `false; echo carried on` carries on and exits with 0;
  with `set -e`, it stops at `false` with status 1;
- without `nounset`, `echo "rm -rf ${dir}/"` prints `rm -rf /`; with
  `set -u`, bash stops on `dir: unbound variable`;
- without `pipefail`, `false | cat` succeeds, even under `set -eu`; with
  `set -euo pipefail` it fails, and the script stops with status 1.

## How to fix it

Put `set -euo pipefail` (`set -eu` in sh) right after the shebang.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
cat "$1" | gzip >backup.gz
echo "saved to ${target_dir}/backup.gz"
```

The script stops at the missing file, with status 1, and, given a file
that exists, at the unset variable (`target_dir: unbound variable`), without
claiming it saved anything.

## What bashq reports

A script is a file with a shebang (`#!`). The options count when the
shebang passes them (`#!/bin/bash -eu`, `#!/usr/bin/env -S bash -euo
pipefail`) or when a `set` at the top level of the file turns them on, in
any spelling: `set -euo pipefail`, `set -e -u -o pipefail`,
`set -o errexit -o nounset`, over one or several lines.

```bash
#!/usr/bin/env bash
set -o errexit -o nounset
set -o pipefail
shopt -po errexit nounset pipefail
```

bashq reports none of these spellings, and `shopt -po` shows the three
options on; so it does with `set -e -u -o pipefail` or `set -euo pipefail`
on line 2.

Options on the shebang apply only when the script runs as a program,
`./shebang.sh`: `bash shebang.sh` reads the shebang as a comment.

```bash
#!/bin/bash -eu
set -o pipefail
false
echo carried on
```

bashq does not report `shebang.sh`. Run as `./shebang.sh`, it stops at
`false` with status 1; run as `bash shebang.sh`, it prints `carried on` and
exits with 0.

`env -S` passes several options on the shebang:

```bash
#!/usr/bin/env -S bash -euo pipefail
shopt -po errexit nounset pipefail
```

bashq does not report it, and run as a program it has the three options on.
`env -S` needs GNU coreutils 8.30 or later, or a BSD `env`.

A later `set +u` turns one off again:

```bash
#!/usr/bin/env bash
set -euo pipefail
set +u
echo "[${nope}]"
```

bashq reports that the script does not set `nounset`, and the script prints
`[]` and exits with 0.

A `set` inside a function (`main`) does not count: bashq cannot tell
whether it runs first, and what runs before it is not covered.

```bash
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

bashq reports that the script sets none of the three. The `false` of the
top level goes unnoticed: the script prints `top level carried on`, then
`main` turns the options on and stops at its own `false`, with status 1.

## What is not reported

- a file without a shebang: it is a library, sourced by scripts whose
  options it inherits;
- `pipefail` in sh: `set -eu` is enough there (dash 0.5.12 rejects
  `set -o pipefail`; newer dash accepts it).

```bash
lib::load() {
  false
  echo "lib carried on"
}
```

bashq does not report this library, `lib.sh`. A script under
`set -euo pipefail` that sources it and calls `lib::load` stops at its
`false`, with status 1.

```bash
#!/bin/sh
set -eu
false
echo carried on
```

bashq does not report this sh script, `run.sh`, and dash stops it at
`false`, with status 1.

## Resources

- [Bash manual: The Set Builtin](https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
- [Google Shell Style Guide](https://google.github.io/styleguide/shellguide.html)
