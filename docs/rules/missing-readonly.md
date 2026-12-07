[Documentation](../README.md) › [Rules](README.md) › `missing-readonly`

# missing-readonly

| Reports | Default |
| --- | --- |
| a global assigned once and never changed is not readonly | on, note |

A global of a script is assigned once, at the top level, to a value with
no expansion, and nothing in the file ever changes it: a constant that
does not say so. `readonly` makes the intent plain and turns an accidental
change into an error.

```text
build.sh:6:1 note OUT_DIR is assigned once and never changed: declare it readonly [missing-readonly]
```

The variable counts as changed when the file, functions included, assigns
it again (`=`, `+=`, `${X:=…}`), declares it (`local`, `declare`, `export`,
`readonly`), uses it as the prefix of a command (`LANG=C sort`), reads into
it (`read`, `mapfile`, `printf -v`, `getopts`), loops over it, changes it
in arithmetic (`(( X++ ))`), or unsets it. Not reported either:

- a value with an expansion (`DIR=$(pwd)`, `LOG="$HOME/log"`): it may differ
  from one run to the next, so the name is not a constant of the code;
- an assignment inside an `if`, a loop or a function, or of an array;
- a library (a file without a shebang): sourcing it twice would fail on a
  readonly variable, and the script that sources it may set it first.

**Fix it.** `readonly OUT_DIR=/srv/build`.
