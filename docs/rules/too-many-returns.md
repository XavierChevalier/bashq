[Documentation](../README.md) › [Rules](README.md) › `too-many-returns`

# too-many-returns

| Reports | Default |
| --- | --- |
| a function has too many return and exit | on, max 5 |

A function has more `return` and `exit` statements than the max (default
5). Each one is a way out a reader has to keep in mind, and a place where
the cleanup at the end of the function is skipped.

```text
lib.sh:12 warning install::run has 7 return and exit statements (max 5) [too-many-returns]
```

Every `return` and `exit` in the body counts, in guards (`|| return 1`)
too, but not those of the functions it declares, which count for
themselves. The code outside functions is not checked.

**Fix it.** Validate the arguments once at the top, move the steps that
each fail in their own way to functions, and let `set -e` stop the script
where a check only re-raises an error.
