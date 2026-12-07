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

```bash file=tools/release.sh mode=755
#!/usr/bin/env bash
echo "released"
```

```console
$ bashq check --rule file-extension tools/release.sh
tools/release.sh:1 note release.sh is an executable with an extension: name it release, and keep .sh for libraries [file-extension]

✗ 1 issue: file-extension 1 (1 file, 0 functions)
```

The extension says nothing to the kernel: the same file, rewritten in awk,
still runs as `release.sh`, and its name now lies about its language.

```console
$ printf '#!/usr/bin/awk -f\nBEGIN { print "released" }\n' >tools/release.sh
$ ./tools/release.sh; echo "exit status: $?"
released
exit status: 0
```

## How to fix it

Rename the executable without its extension. If the file is a library that
scripts source, remove its executable bit instead, and keep `.sh`.

### Compliant solution

```bash file=tools/release mode=755
#!/usr/bin/env bash
echo "released"
```

```bash file=lib/release.sh
# Release helpers: source this file.
release::name() { echo "release-$1"; }
```

```bash file=ship mode=755
#!/usr/bin/env bash
"${0%/*}/tools/release"
```

```console
$ bashq check --rule file-extension tools/release lib/release.sh ship
✓ No issues (3 files, 1 function)
$ ./ship
released
```

The command keeps its name when its language changes, and its callers do
not change:

```console
$ printf '#!/usr/bin/awk -f\nBEGIN { print "released" }\n' >tools/release
$ ./ship; echo "exit status: $?"
released
exit status: 0
```

The library is sourced without the executable bit, and cannot be run as a
command by mistake (126: not executable):

```console
$ bash -c 'source lib/release.sh && release::name 1.2'
release-1.2
$ ./lib/release.sh 2>/dev/null; echo "exit status: $?"
exit status: 126
```

## What bashq reports

An executable file (any of its `x` bits set) whose name ends in `.sh` or
`.bash`. The finding is on line 1:

```console
$ printf '#!/usr/bin/env bash\necho "collected"\n' >tools/gc.bash && chmod +x tools/gc.bash
$ bashq check --rule file-extension tools/gc.bash
tools/gc.bash:1 note gc.bash is an executable with an extension: name it gc, and keep .bash for libraries [file-extension]

✗ 1 issue: file-extension 1 (1 file, 0 functions)
```

## What is not reported

bashq reads the file mode: a `.sh` file without the executable bit is a
library, and a file it cannot `stat` is skipped.

```console
$ chmod -x tools/gc.bash && bashq check --rule file-extension tools/gc.bash
✓ No issues (1 file, 0 functions)
```

## Resources

- [Google shell style guide: File Extensions](https://google.github.io/styleguide/shellguide.html#file-extensions)
- [Bash manual: Shell Scripts](https://www.gnu.org/software/bash/manual/bash.html#Shell-Scripts):
  the `#!` line names the interpreter.
