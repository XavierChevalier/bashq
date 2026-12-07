[Documentation](../README.md) › [Rules](README.md) › `redundant-jump`

# redundant-jump

| Reports | Default |
| --- | --- |
| a return or continue that changes nothing | on, note |

A `return` with no status as the last command of a function, or a
`continue` (`continue 1`) as the last command of a loop body. Both do what
reaching the end does anyway. Severity `note`.

```text
lib.sh:18:3 note return at the end of a function changes nothing: remove it [redundant-jump]
```

`return 1`, a `return` that is not the last command, `continue 2`, and a
function whose only command is `return` (that is `empty-function`) are not
reported. Nor is the `return` of a function that a trap runs, directly or
through other functions: there, bash 5.2 and earlier return the status
from before the trap, not the status of the last command (bash 5.3 returns
the last command's), so removing the `return` can change the status.

**Fix it.** Remove the jump.
