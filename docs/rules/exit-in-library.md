[Documentation](../README.md) › [Rules](README.md) › `exit-in-library`

# exit-in-library

| Reports | Default |
| --- | --- |
| a library function exits the script that sourced it | on |

A function of a library calls `exit`. Called from a script that sourced the
library, `exit` ends that script, which cannot handle the error, clean up,
or try something else.

```text
lib/net.sh:12:5 warning exit in a library function ends the script that sourced it, which cannot handle the error: return a status instead [exit-in-library]
```

A library is defined as for [`library-side-effects`](library-side-effects.md).
`exit` in a subshell, `( … )` or `$( … )`, only ends the subshell and is not
reported. A script (with a shebang) may exit from its own functions:
`die() { echo "$1" >&2; exit 1; }` is fine there.

**Fix it.** `return 1`, and let the caller decide: `net::fetch "$url" || exit 1`.
