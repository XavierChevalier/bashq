[Documentation](../README.md) › [Rules](README.md) › `self-assignment`

# self-assignment

| Reports | Default |
| --- | --- |
| a variable is assigned its own value | on |

A variable is assigned its own value: `x=$x`, `x="${x}"`. The line does
nothing to a set variable. An unset one becomes set and empty (say so with
`x=${x-}`), or, under `set -u`, the line stops the script.

```text
backup.sh:7 warning x is assigned its own value: the line does nothing [self-assignment]
```

Not reported: `local x=$x` and `export X=$X`, which copy the value into a
new scope or export it; `x=${x:-default}` and any other expansion with an
operator; `x+=$x`.

**Fix it.** Delete the line, or assign what was meant.
