[Documentation](../../docs/README.md) › [Rules](../README.md) › `missing-double-dash`

# missing-double-dash

| Reports | Default |
| --- | --- |
| a variable passed as a file to rm, cp, mv… without -- | on |

## Why is this an issue?

A command reads every word that starts with `-` as an option, until a `--`.
When a file name comes from a variable, and the value starts with `-`, the
name becomes an option: `rm "$f"` with `f=-rf` is `rm -rf`. A file named
`-rf` is not removed, and when a directory follows on the line, it is
removed with all it holds.

### Noncompliant code example

```bash file=cleanup.sh
#!/usr/bin/env bash
f=$1
rm "$f"
```

A file named `-rf` is in the directory; the script is asked to remove it:

```console
$ bashq check --rule missing-double-dash cleanup.sh
cleanup.sh:3:4 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]

✗ 1 issue: missing-double-dash 1 (1 file, 0 functions)
$ touch -- -rf && bash cleanup.sh -rf; echo "exit status: $?"
exit status: 0
$ [[ -e ./-rf ]] && echo "-rf is still there"
-rf is still there
```

`rm` took `-rf` for its options, found no file to remove, and succeeded in
silence. With a directory after the name, the same mistake removes the
directory:

```console
$ mkdir -p keep/data && bash -c 'f=$1; rm "$f" keep' _ -rf; echo "exit status: $?"
exit status: 0
$ [[ -e keep ]] || echo "keep is gone"
keep is gone
```

## How to fix it

Put `--` before the operands: `rm -- "$f"`. Or make relative names start
with a literal: `rm ./"$f"`.

### Compliant solution

```bash file=cleanup.sh
#!/usr/bin/env bash
f=$1
rm -- "$f"
```

```console
$ bashq check --rule missing-double-dash cleanup.sh
✓ No issues (1 file, 0 functions)
$ bash cleanup.sh -rf; echo "exit status: $?"
exit status: 0
$ [[ -e ./-rf ]] || echo "-rf is removed"
-rf is removed
$ touch -- -rf && bash -c 'rm ./"$1"' _ -rf; echo "exit status: $?"
exit status: 0
$ [[ -e ./-rf ]] || echo "-rf is removed"
-rf is removed
```

With `--`, a name `-rf` before a directory is a file that does not exist,
and the directory, which `rm` without `-r` does not remove, stays:

```console
$ mkdir -p keep/data && bash -c 'f=$1; rm -- "$f" keep' _ -rf 2>/dev/null; echo "exit status: $?"
exit status: 1
$ [[ -e keep/data ]] && echo "keep/data is still there"
keep/data is still there
```

## What bashq reports

A file command (`rm`, `cp`, `mv`, `ln`, `touch`, `mkdir`, `rmdir`, `cat`,
`ls`, `chmod`, `chown`, `chgrp`) or `grep` that takes an operand starting
with an expansion, with no `--` before it. For `grep`, the pattern counts
too, unless it is given with `-e` or `-f`. `chmod`'s mode and `chown`'s
owner are skipped.

A path from a plain `readlink`, which prints a link's target as it is
stored, and from `dirname` of a name, are reported too:

```bash file=more.sh
#!/usr/bin/env bash
grep "$1" notes.txt
target=$(readlink "$2")
rm "$target"
dir=$(dirname -- "$3")
rm -r "$dir"
```

```console
$ bashq check --rule missing-double-dash more.sh
more.sh:2:6 warning grep takes the pattern from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
more.sh:4:4 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
more.sh:6:7 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]

✗ 3 issues: missing-double-dash 3 (1 file, 0 functions)
$ ln -s -- -rf link && readlink link
-rf
$ dirname -- -rf/x
-rf
```

A pattern that starts with `-` is an option of `grep`: here `-x`, and the
file name became the pattern, searched in the empty standard input:

```console
$ printf '%s\n' -x y >notes.txt
$ grep "-x" notes.txt; echo "exit status: $?"
exit status: 1
$ grep -e "-x" notes.txt; echo "exit status: $?"
-x
exit status: 0
```

## What is not reported

- a word that starts with a literal (`./"$f"`, `"/srv/$f"`);
- a word that starts with a variable that, in the whole file, only ever
  holds a value starting with `/`, `./`, `../` or `~`, or the output of
  `mktemp`, `pwd`, `realpath` or `readlink -f` (`-e`, `-m`), or of
  `dirname` of such a path or of the script's own (`$0`,
  `${BASH_SOURCE[0]}`) (assignments and the words of `for` loops);
- `"$@"` and `$*`: a wrapper passes its own arguments, options included, on
  purpose.

```bash file=kept.sh
#!/usr/bin/env bash
f=$1
rm ./"$f"
rm "/srv/$f"
tmp=$(mktemp)
here=$(pwd)
abs=$(realpath -- "$f")
target=$(readlink -f -- "$f")
dir=$(dirname "${BASH_SOURCE[0]}")
rm "$tmp" "$here/x" "$abs" "$target" "$dir/x"
chmod "$mode" -- "$f"
grep -e "$pattern" -- "$f"
search() { grep -E "$@"; }
```

```console
$ bashq check --rule missing-double-dash kept.sh
✓ No issues (1 file, 1 function)
```

These commands print absolute paths, which never start with `-`, even for
a name that does:

```console
$ touch -- -rf
$ tmp=$(TMPDIR=$PWD mktemp) && [[ $tmp == /* ]] && echo "mktemp: absolute" && rm -f -- "$tmp"
mktemp: absolute
$ [[ $(pwd) == /* ]] && echo "pwd: absolute"
pwd: absolute
$ [[ $(realpath -- -rf) == /* ]] && echo "realpath: absolute"
realpath: absolute
$ [[ $(readlink -f -- link) == /* ]] && echo "readlink -f: absolute"
readlink -f: absolute
```

And a wrapper passes its options on purpose:

```console
$ printf '%s\n' Error >log.txt
$ bash -c 'search() { grep "$@"; }; search -i error log.txt'
Error
```

## Resources

- [POSIX: Utility Syntax Guidelines](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap12.html#tag_12_02),
  guideline 10: "The first `--` argument that is not an option-argument
  should be accepted as a delimiter indicating the end of options."
- [ShellCheck SC2035](https://www.shellcheck.net/wiki/SC2035): use `./*glob*`
  or `-- *glob*` so names with dashes are not read as options.
