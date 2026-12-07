[Documentation](../README.md) › [Rules](README.md) › `global-variables`

# global-variables

| Reports | Default |
| --- | --- |
| a file has too many global variables | on, max 20 |

A file has more global variables than the max (default 20). The finding is
on line 1, for the whole file.

A global is a name assigned outside functions (a plain assignment,
`declare`, `typeset`, `export`, a `for` variable), or declared with
`declare -g` in a function; each name counts once. Names made `readonly`
anywhere in the file (`readonly A=1`, `declare -r`) are constants, not
state, and do not count. Neither do assignments in a subshell (`( … )`,
`$( … )`) nor prefix assignments (`LC_ALL=C sort`), which do not last.

```text
release.sh:1 warning file has 26 global variables: pass values as arguments, or make the constants readonly (max 20) [global-variables]
```

Every function can read and change a global, so each one is state that
the whole file shares.

**Fix it.** Make the constants `readonly`, pass values to functions as
arguments, and keep the state a function needs in its `local` variables.
