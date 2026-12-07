[Documentation](../README.md) › [Rules](README.md) › `duplicate-function`

# duplicate-function

| Reports | Default |
| --- | --- |
| a function is defined twice: the last one wins | on |

A function is defined twice where both definitions run together: the later
one silently replaces the first.

```text
run.sh:12:1 warning log is already defined at lib/log.sh:3: this definition replaces it [duplicate-function]
```

Two definitions run together when they are both at the top level of one
file, or in two files of which one sources the other (directly or not),
or that a third one sources. Sourcing is read from `source x` and `. x`,
matched on the literal end of the path (`"$(dirname "$0")/lib/log.sh"`
matches `lib/log.sh`; of several, the one beside the script). The later
definition is the one bash runs last: a sourced file's definitions come
where the `source` is, so a library sourced after the script's own `log`
replaces it. Not reported:

- two independent scripts that each define `usage` or `main`;
- alternatives in the branches of an `if`
  (`if mac; then f() { …; }; else f() { …; }; fi`), and functions declared
  inside a function.

**Fix it.** Keep one definition. If the script overrides a library
function on purpose, give the new one its own name.
