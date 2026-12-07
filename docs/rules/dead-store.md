[Documentation](../README.md) › [Rules](README.md) › `dead-store`

# dead-store

| Reports | Default |
| --- | --- |
| a value is assigned, then overwritten before it is read | on |

A variable is assigned, then assigned again before anything can read the
first value: the first assignment does nothing.

```text
setup.sh:14:3 warning the value of mode is overwritten before it is read: remove this assignment [dead-store]
```

Bash variables are dynamic: a function, or a child process when the
variable is exported, can read a value without naming it in the code. So
the rule only reports what is certain: the second assignment follows the
first in the same block, with only assignments of other variables in
between, and neither their values nor the new one expands the variable,
uses indirection (`${!name}`) or runs code (`$( … )`, `<( … )`), which
could read it. Plain assignments count, `x=v` and `local x=v` (also
`declare`, `typeset`); appends (`x+=v`), array elements, `declare -n` and
variables whose assignment does something (`SECONDS`, `RANDOM`, `OPTIND`)
do not.

`local out=""` followed by `out=$(cmd)` is not reported: the substitution
could read `out`, and the empty first value is a common style.

**Fix it.** Remove the first assignment, or use the value before replacing
it.
