[Documentation](../README.md) › [Rules](README.md) › `glob-without-nullglob`

# glob-without-nullglob

| Reports | Default |
| --- | --- |
| a loop over a glob runs once on the pattern when nothing matches | on |

A `for` loop iterates over an unquoted glob (`*.log`, `"$dir"/*/`) in a file
that never sets `nullglob` or `failglob`, and its body does not start by
checking that the file exists. With no match, bash leaves the pattern as it
is, and the body runs once on a file named `*.log`.

```text
rotate.sh:8:1 warning with no match, the loop runs once on the pattern itself: shopt -s nullglob, or start the body with [[ -e $f ]] || continue [glob-without-nullglob]
```

The check counts when the first statement of the body tests a path built
from the loop variable: `[[ -e $f ]] || continue`, `[ -f "$f" ] || break`,
`if [[ -d $d ]]; then`. `shopt -s nullglob` or `failglob` anywhere in the
file turns the rule off for it.

**Fix it.** `shopt -s nullglob` before the loop, or
`[[ -e $f ]] || continue` as its first line.
