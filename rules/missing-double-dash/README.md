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

`cleanup.sh`:

```bash
#!/usr/bin/env bash
f=$1
rm "$f"
```

```text
cleanup.sh:3:4 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
```

When a file named `-rf` is in the directory and the script is asked to
remove it (`bash cleanup.sh -rf`), `rm` takes `-rf` for its options, finds
no file to remove, and succeeds in silence: the file `-rf` is still there.
With a directory after the name (`rm "$f" keep`), the same mistake removes
the directory and all it holds.

## How to fix it

Put `--` before the operands: `rm -- "$f"`. Or make relative names start
with a literal: `rm ./"$f"`. [`bashq fix`](../../docs/cli.md#bashq-fix) puts
the `--` where no word can be an option.

### Compliant solution

```bash
#!/usr/bin/env bash
f=$1
rm -- "$f"
```

Now `bash cleanup.sh -rf` removes the file named `-rf`; so does
`rm ./"$1"`. With `--`, a name `-rf` before a directory is a file that does
not exist: `rm` fails (status 1), and the directory, which `rm` without
`-r` does not remove, stays.

## What bashq reports

A file command (`rm`, `cp`, `mv`, `ln`, `touch`, `mkdir`, `rmdir`, `cat`,
`ls`, `chmod`, `chown`, `chgrp`) or `grep` that takes an operand starting
with an expansion, with no `--` before it. For `grep`, the pattern counts
too, unless it is given with `-e` or `-f`. `chmod`'s mode, `chown`'s owner
and `chgrp`'s group are skipped.

A path from a plain `readlink`, which prints a link's target as it is
stored, and from `dirname` of a name, are reported too:

```bash
#!/usr/bin/env bash
grep "$1" notes.txt
target=$(readlink "$2")
rm "$target"
dir=$(dirname -- "$3")
rm -r "$dir"
```

```text
more.sh:2:6 warning grep takes the pattern from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
more.sh:4:4 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
more.sh:6:7 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
```

A link to a file named `-rf` makes `readlink` print `-rf`, and
`dirname -- -rf/x` prints `-rf`.

A pattern that starts with `-` is an option of `grep`: `grep "-x" notes.txt`
reads `-x` as an option, takes the file name for the pattern, searches the
empty standard input, and fails (status 1) even when `notes.txt` holds a
line `-x`. `grep -e "-x" notes.txt` finds it.

## What is not reported

- a word that starts with a literal (`./"$f"`, `"/srv/$f"`);
- a word that starts with a variable that, in the whole file, only ever
  holds a value starting with `/`, `./`, `../` or `~`, or the output of
  `mktemp`, `pwd`, `realpath` or `readlink -f` (`-e`, `-m`), or of
  `dirname` of such a path or of the script's own (`$0`,
  `${BASH_SOURCE[0]}`) (assignments and the words of `for` loops);
- the value of an option, which is no operand: `touch -d "$date" -- "$f"`,
  `mkdir -pm "$mode" -- "$dir"`, `cp -t "$dir" -- "$f"`;
- `"$@"` and `$*`: a wrapper passes its own arguments, options included, on
  purpose.

```bash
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
touch -d "$date" -- "$f"
grep -e "$pattern" -- "$f"
search() { grep -E "$@"; }
```

None of these is reported. `mktemp`, `pwd`, `realpath` and `readlink -f`
print absolute paths, which never start with `-`, even for a name that
does (`realpath -- -rf`). And a wrapper passes its options on purpose:
`search() { grep "$@"; }; search -i error log.txt` finds `Error`.

## Resources

- [POSIX: Utility Syntax Guidelines](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap12.html#tag_12_02),
  guideline 10: "The first `--` argument that is not an option-argument
  should be accepted as a delimiter indicating the end of options."
- [ShellCheck SC2035](https://www.shellcheck.net/wiki/SC2035): use `./*glob*`
  or `-- *glob*` so names with dashes are not read as options.
