[Documentation](../README.md) › [Rules](README.md) › `functions-first`

# functions-first

| Reports | Default |
| --- | --- |
| a function is defined after code that runs | on, note |

A function is defined, at the top level, after code that runs: a reader
has to look for the definitions between the steps, and a step that runs
before a definition cannot call it. Every function defined after the first
command that runs is reported, with the line of that command.

```text
sync.sh:40 note upload is defined after code that runs (line 12): define the functions first, after the constants [functions-first]
```

Assignments, declarations, `set`, `shopt`, `trap`, `umask`, `source` and
`.` do not count as code that runs: constants and setup may come first.
Functions defined inside other functions are not checked.

**Fix it.** Move the functions up, after the constants, and the code that
runs to the end of the file, ideally in a `main` function.
