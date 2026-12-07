[Documentation](../README.md) › [Rules](README.md) › `missing-double-dash`

# missing-double-dash

| Reports | Default |
| --- | --- |
| a variable passed as a file to rm, cp, mv… without -- | on |

A file command (`rm`, `cp`, `mv`, `ln`, `touch`, `mkdir`, `rmdir`, `cat`,
`ls`, `chmod`, `chown`, `chgrp`) or `grep` takes an operand that starts
with an expansion, with no `--` before it. A value starting with `-` is
read as an option: `rm "$f"` with `f=-rf` is `rm -rf`.

```text
cleanup.sh:9:7 warning rm takes a file from an expansion: a value starting with - is read as an option; put -- before it [missing-double-dash]
```

For `grep`, the pattern counts too, unless it is given with `-e` or `-f`.
`chmod`'s mode and `chown`'s owner are skipped. Not reported:

- a word that starts with a literal (`./"$f"`, `"/srv/$f"`);
- a word that starts with a variable that, in the whole file, only ever
  holds a value starting with `/`, `./`, `../` or `~`, or the output of
  `mktemp`, `pwd`, `realpath` or `readlink -f` (`-e`, `-m`), or of
  `dirname` of such a path or of the script's own (`$0`,
  `${BASH_SOURCE[0]}`) (assignments and the words of `for` loops). A plain
  `readlink` prints a link's target as it is stored, and `dirname -- -rf/x`
  prints `-rf`: both are reported;
- `"$@"` and `$*`: a wrapper passes its own arguments, options included, on
  purpose.

**Fix it.** `rm -f -- "$f"`, or prefix relative names: `./"$f"`.
