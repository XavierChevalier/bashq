[Documentation](../README.md) › [Rules](README.md) › `function-parameters`

# function-parameters

| Reports | Default |
| --- | --- |
| a function takes too many positional parameters | on, max 5 |

A function reads a positional parameter higher than the max (default 5):
`$6`, `${10}`. A caller has to pass them all, in order, with no name to say
which is which.

```text
lib.sh:12 warning backup::run takes 7 positional parameters (max 5) [function-parameters]
```

The value is the highest `$N` the function reads, in its body or in a
`$( … )` in it, but not in the functions it declares, which count for
themselves. `$0`, `$@`, `$*` and `$#` are not parameters. The code outside
functions reads the script's arguments and is not checked.

**Fix it.** Take options (`--host`, `--retries`), parsed with `getopts` or a
`case`, or pass an array name (`local -n hosts=$1`).
