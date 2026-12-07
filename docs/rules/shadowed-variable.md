[Documentation](../README.md) › [Rules](README.md) › `shadowed-variable`

# shadowed-variable

| Reports | Default |
| --- | --- |
| a local hides a global from the functions it calls | on |

A function declares a `local` that hides a global from the functions it
calls. Bash scopes are dynamic: while `run`, which declares `local count`,
calls `bump`, the `count` that `bump` reads and changes is `run`'s local,
not the global it means.

```text
counter.sh:6:9 warning local count in run hides the global count that bump uses: rename one of them [shadowed-variable]
```

A global is a variable assigned outside functions. The local is reported
when a function called from its function, directly or through other calls
in the same file, uses the global (reads or assigns it) without declaring
it local itself. A local named like a global is not reported on its own:
that is what `local` is for. `declare -g` names the global and is not a
local.

**Fix it.** Rename the local, or pass the value as an argument.
