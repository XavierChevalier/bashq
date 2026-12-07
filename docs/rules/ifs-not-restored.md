[Documentation](../README.md) › [Rules](README.md) › `ifs-not-restored`

# ifs-not-restored

| Reports | Default |
| --- | --- |
| IFS is changed for the whole script | on |

`IFS` is assigned for the rest of the script, or for the callers of a
function: at the top level, or in a function without `local IFS`, with no
restore after it in the same scope. Every later unquoted expansion and
every `read` splits on the new value.

```text
import.sh:6:3 warning IFS is changed for everything that follows: use local IFS, a prefix (IFS=, read …), or restore it [ifs-not-restored]
```

A restore is an assignment of a saved value (`IFS=$old_ifs`), of the
default (`IFS=$' \t\n'`), or `unset IFS`, after the change. Not reported: a
prefix assignment (`IFS=, read -r a b`), which lasts one command; a change
in a subshell; the strict mode's `IFS=$'\n\t'` at the top level, set for
the whole script on purpose.

**Fix it.** `local IFS=,` in a function, or `IFS=, read -r a b` for one
command.
