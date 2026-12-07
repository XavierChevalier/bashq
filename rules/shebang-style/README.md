[Documentation](../../docs/README.md) › [Rules](../README.md) › `shebang-style`

# shebang-style

| Reports | Default |
| --- | --- |
| the scripts of a project mix shebangs | on, note |

## Why is this an issue?

`#!/bin/bash` and `#!/usr/bin/env bash` run the same shell in two
different ways: the first runs the bash at that fixed path, the second the
first `bash` on the `PATH`, which may be another version (Homebrew's on
macOS, a Nix one, a bash built for CI). In a project that mixes them, two
scripts run by the same user can run two different bashes, and a script
that works when called from one place breaks from another. Which way to
use is the project's choice; mixing them is the issue.

### Noncompliant code example

Two scripts of the project, `tools/build` and `tools/test`, use `env`:

```bash
#!/usr/bin/env bash
echo "$BASH"
```

and a third, `tools/gc`, a fixed path:

```bash
#!/bin/bash
echo "$BASH"
```

With another bash first on the `PATH`, `tools/build` runs it, and
`tools/gc` still runs `/bin/bash`.

## How to fix it

Use the project's shebang: the one most of its scripts running that shell
use.

### Compliant solution

`tools/gc`, like the other scripts:

```bash
#!/usr/bin/env bash
echo "$BASH"
```

With another bash first on the `PATH`, `tools/gc` now runs it too.

## What bashq reports

The way most scripts running a shell use is the convention, and each script
that runs that shell another way is reported, on line 1. The count is of
the scripts that run the same shell:

```text
tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (2 of 3): use one [shebang-style]
```

Options do not count: `#!/bin/bash -e` is `#!/bin/bash`, reported the same
way, and runs the same bash with `-e` on.

On a tie, the convention is the first script's, in path order: of `tie/a`
(`#!/bin/bash`) and `tie/b` (`#!/usr/bin/env bash`), `tie/b` is reported.

## What is not reported

- `env -S` and `env VAR=x` forms, read as `env`: `#!/usr/bin/env -S bash -e`
  is `#!/usr/bin/env bash`, and runs the first bash on the `PATH` with `-e`
  on; so does `#!/usr/bin/env -S LC_ALL=C bash`, with `LC_ALL` set to `C`
  (without `-S`, Linux passes `LC_ALL=C bash` to `env` as one word, and the
  script does not run bash);
- a script of another shell: `#!/bin/sh` is not a variant of
  `#!/usr/bin/env bash`, it runs another shell and is compared apart;
- a library, which has no shebang: it is not counted either, so a project
  of one `#!/usr/bin/env bash` script, one `#!/bin/bash` script and a
  library reports `(1 of 2)`.

## Resources

- [Google shell style guide: Which Shell to Use](https://google.github.io/styleguide/shellguide.html#which-shell-to-use)
- [Bash manual: Shell Scripts](https://www.gnu.org/software/bash/manual/bash.html#Shell-Scripts)
