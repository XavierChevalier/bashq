[Documentation](../README.md) › [Rules](README.md) › `test-brackets`

# test-brackets

| Reports | Default |
| --- | --- |
| [ … ] or test in a bash script instead of [[ … ]] | on, note |

A `[ … ]` or `test …` in a script whose shell has `[[ … ]]`. `[[ … ]]` does
not split words nor expand globs in its operands, so `[[ -n $x ]]` works
when `$x` is empty or has spaces, and it knows `&&`, `||`, pattern `==` and
`=~`.

```text
backup.sh:30:6 note [ in a bash script: use [[ … ]], which does not split words nor expand globs [test-brackets]
```

A script has `[[ … ]]` when its shebang names bash, ksh, zsh or mksh
(`#!/bin/bash`, `#!/usr/bin/env bash`, `#!/usr/bin/env -S bash -e`), or,
without a shebang, when its name ends in `.bash`. A `#!/bin/sh` or
`#!/bin/dash` script is exempt: `[[` is not POSIX. So is a `.sh` file
without a shebang, which may be a POSIX library.

**Fix it.** `if [[ -f "${file}" ]]; then`; replace `-a` and `-o` with `&&`
and `||` inside `[[ … ]]`.
