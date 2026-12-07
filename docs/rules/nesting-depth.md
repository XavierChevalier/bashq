[Documentation](../README.md) › [Rules](README.md) › `nesting-depth`

# nesting-depth

| Reports | Default |
| --- | --- |
| control structures are nested too deep | on, max 4 |

A function opens more than the max control structures inside each other.
The line reported is the structure that goes over. The default of 4 allows a
loop in a loop in an `if` in a `case`. The code outside functions is held to
the same max, as `(top level)`.

**Fix it.** As for cognitive complexity: early returns, and inner loops in
functions of their own.
