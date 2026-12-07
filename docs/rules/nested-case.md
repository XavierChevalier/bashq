[Documentation](../README.md) › [Rules](README.md) › `nested-case`

# nested-case

| Reports | Default |
| --- | --- |
| a case inside a case | on |

A `case` sits in a branch of another `case`, directly or in a `$( … )`.
Each inner `case` is reported once. A `case` in a function declared inside
a branch is that function's, and is not reported.

```text
cli.sh:61:7 warning case inside a case: move the inner one to a function [nested-case]
```

**Fix it.** Move the inner `case` to a function named after what it
decides.
