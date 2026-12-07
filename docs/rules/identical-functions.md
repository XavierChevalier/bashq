[Documentation](../README.md) › [Rules](README.md) › `identical-functions`

# identical-functions

| Reports | Default |
| --- | --- |
| two functions have the same body | on |

Two functions have the same body, in any files of the project: a copy that
will drift. The finding is on the later one and names the first.

```text
tools/rollback.sh:8:1 warning rollback_switch has the same body as switch_release at tools/release.sh:46: keep one, in a library both source [identical-functions]
```

Bodies are compared once printed in canonical form, one command per line:
`{ a; b; c; }` and the same commands over three lines are the same body.
Quoting and comments count. Bodies of fewer than 3 commands are not
compared: two one-line wrappers alike are no copy worth a library. A
function with a `( … )` body runs in a subshell and never matches one with
a `{ … }` body. The same function defined twice in one file is
`duplicate-function`'s finding, not this one's.

Larger copies are also `duplication` findings; this rule finds the short
ones it misses, and names the function.

**Fix it.** Keep one function in a library that both scripts source.
