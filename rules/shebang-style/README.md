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

Two scripts of the project use `env`, one a fixed path:

```bash file=tools/build mode=755
#!/usr/bin/env bash
echo "$BASH"
```

```bash file=tools/test mode=755
#!/usr/bin/env bash
echo "$BASH"
```

```bash file=tools/gc mode=755
#!/bin/bash
echo "$BASH"
```

```console
$ bashq check --rule shebang-style tools
tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (2 of 3): use one [shebang-style]

✗ 1 issue: shebang-style 1 (3 files, 0 functions)
```

With another bash first on the `PATH`, `tools/build` runs it, and `tools/gc`
does not:

```console
$ mkdir other && ln -s "$(command -v bash)" other/bash
$ PATH="$PWD/other:$PATH" ./tools/build
…/other/bash
$ PATH="$PWD/other:$PATH" ./tools/gc
/bin/bash
```

## How to fix it

Use the project's shebang: the one most of its scripts running that shell
use.

### Compliant solution

```bash file=tools/gc mode=755
#!/usr/bin/env bash
echo "$BASH"
```

```console
$ bashq check --rule shebang-style tools
✓ No issues (3 files, 0 functions)
$ PATH="$PWD/other:$PATH" ./tools/gc
…/other/bash
```

## What bashq reports

The way most scripts running a shell use is the convention, and each script
that runs that shell another way is reported, on line 1. The count is of
the scripts that run the same shell.

Options do not count: `#!/bin/bash -e` is `#!/bin/bash`, and runs the same
bash with `-e` on:

```console
$ printf '#!/bin/bash -e\necho "$BASH $-"\n' >tools/gc
$ bashq check --rule shebang-style tools
tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (2 of 3): use one [shebang-style]

✗ 1 issue: shebang-style 1 (3 files, 0 functions)
$ ./tools/gc
/bin/bash e…
```

On a tie, the convention is the first script's, in path order:

```bash file=tie/a mode=755
#!/bin/bash
```

```bash file=tie/b mode=755
#!/usr/bin/env bash
```

```console
$ bashq check --rule shebang-style tie
tie/b:1 note #!/usr/bin/env bash runs bash, the other bash scripts use #!/bin/bash (1 of 2): use one [shebang-style]

✗ 1 issue: shebang-style 1 (2 files, 0 functions)
```

## What is not reported

- `env -S` and `env VAR=x` forms, read as `env`: `#!/usr/bin/env -S bash -e`
  is `#!/usr/bin/env bash`, and runs the first bash on the `PATH` with `-e`
  on; so does `#!/usr/bin/env -S LC_ALL=C bash` (without `-S`, Linux
  passes `LC_ALL=C bash` to `env` as one word, and the script does not run
  bash);
- a script of another shell: `#!/bin/sh` is not a variant of
  `#!/usr/bin/env bash`, it runs another shell and is compared apart;
- a library, which has no shebang.

```console
$ printf '#!/usr/bin/env -S bash -e\necho "$BASH $-"\n' >tools/gc
$ bashq check --rule shebang-style tools
✓ No issues (3 files, 0 functions)
$ PATH="$PWD/other:$PATH" ./tools/gc
…/other/bash e…
$ printf '#!/usr/bin/env -S LC_ALL=C bash\necho "$BASH $LC_ALL"\n' >tools/gc
$ bashq check --rule shebang-style tools
✓ No issues (3 files, 0 functions)
$ PATH="$PWD/other:$PATH" ./tools/gc
…/other/bash C
$ printf '#!/bin/sh\necho sh\n' >tools/gc
$ bashq check --rule shebang-style tools
✓ No issues (3 files, 0 functions)
$ printf '# Helpers: source this file.\nf() { :; }\n' >tools/lib.sh
$ printf '#!/bin/bash\n' >tools/gc
$ bashq check --rule shebang-style tools/build tools/gc tools/lib.sh
tools/gc:1 note #!/bin/bash runs bash, the other bash scripts use #!/usr/bin/env bash (1 of 2): use one [shebang-style]

✗ 1 issue: shebang-style 1 (3 files, 1 function)
```

## Resources

- [Google shell style guide: Which Shell to Use](https://google.github.io/styleguide/shellguide.html#which-shell-to-use)
- [Bash manual: Shell Scripts](https://www.gnu.org/software/bash/manual/bash.html#Shell-Scripts)
