[Documentation](../README.md) › [Rules](README.md) › `main-function`

# main-function

| Reports | Default |
| --- | --- |
| a long script runs its code without a main function | on, max 50 |

A script longer than the max (default 50 lines) does its work at the top
level instead of in a `main` function called on its last line. A reader
has to read the whole file to find where it starts, and the top-level
variables are globals of every function.

```text
backup.sh:1 warning script is 84 lines long and runs its code at the top level: move it into a main function, called last with main "$@" (max 50) [main-function]
```

The top level may hold, in any order, function definitions, assignments
and declarations (`readonly`, `export`, `declare`), and setup commands:
`set`, `shopt`, `trap`, `umask`, `source` and `.`. Its last statement may
call a function of the file: `main "$@"`, or the guarded forms
`[[ "${BASH_SOURCE[0]}" == "$0" ]] && main "$@"` and the same in an `if`.
Anything else, a command, a loop, an `if`, is code that runs at the top
level. Libraries (no shebang) are not checked.

**Fix it.** Move the top-level code into `main() { … }` and end the script
with `main "$@"`.
