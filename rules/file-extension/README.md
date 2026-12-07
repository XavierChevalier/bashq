[Documentation](../../docs/README.md) › [Rules](../README.md) › `file-extension`

# file-extension

| Reports | Default |
| --- | --- |
| an executable script ends in .sh or .bash | on, note |

## Why is this an issue?

An executable is a command: its callers run it by its name, and the kernel
picks its interpreter from the shebang, never from the extension. A `.sh`
in the name of a command puts the language in its interface: rewritten in
Python or awk, the command either keeps a name that lies, or every caller
changes. A library, which scripts `source`, is the file whose language
matters: it ends in `.sh` and needs no executable bit. This is the
convention of
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#file-extensions).

### Noncompliant code example

An executable `tools/release.sh`:

```bash
#!/usr/bin/env bash
echo "released"
```

The extension says nothing to the kernel: the same file, rewritten in awk,
still runs as `tools/release.sh` and prints `released`, and its name now
lies about its language.

## How to fix it

Rename the executable without its extension. If the file is a library that
scripts source, remove its executable bit instead, and keep `.sh`.

### Compliant solution

The executable `tools/release`:

```bash
#!/usr/bin/env bash
echo "released"
```

The library `lib/release.sh`, without the executable bit:

```bash
# Release helpers: source this file.
release::name() { echo "release-$1"; }
```

A caller, `ship`, runs the command by its name:

```bash
#!/usr/bin/env bash
"${0%/*}/tools/release"
```

The command keeps its name when its language changes: `tools/release`
rewritten in awk still prints `released` when `ship` runs it, and `ship`
does not change.

The library is sourced without the executable bit
(`source lib/release.sh && release::name 1.2` prints `release-1.2`), and
cannot be run as a command by mistake: `./lib/release.sh` fails with status
126, not executable.

## What bashq reports

An executable file (any of its `x` bits set) whose name ends in `.sh` or
`.bash`. The finding is on line 1:

```text
tools/gc.bash:1 note gc.bash is an executable with an extension: name it gc, and keep .bash for libraries [file-extension]
```

## What is not reported

bashq reads the file mode: a `.sh` file without the executable bit is a
library, and a file it cannot `stat` is skipped.

## Resources

- [Google shell style guide: File Extensions](https://google.github.io/styleguide/shellguide.html#file-extensions)
- [Bash manual: Shell Scripts](https://www.gnu.org/software/bash/manual/bash.html#Shell-Scripts):
  the `#!` line names the interpreter.
