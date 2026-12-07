[Documentation](../README.md) › [Rules](README.md) › `unused-function`

# unused-function

| Reports | Default |
| --- | --- |
| a function is never called, in any file | on |

A function is never called, in any file analysed in the same run. Dead
functions mislead: a reader assumes they matter, and they rot unnoticed.

```text
lib/net.sh:42:1 warning fetch_retry is never called, in any file: remove it [unused-function]
```

Any word of the code that names the function counts as a use, not only a
call: a callback passed as an argument (`with_retry ping_host`), a `trap '…'`
string, `complete -F _comp`, `export -f f` for a `bash -c f`. Even a word
that cannot call it counts: `xargs -n1 f` and `timeout 5 f` run a program
named `f`, never the function. A use inside the function itself
(recursion) does not count, nor does a comment. `main "$@"` at the bottom of a script is a call like any other.
In a [bashx](https://github.com/XavierChevalier/bashx) test file
(`*.test.sh`), the cases (`test_*`) and the hooks `before_all`,
`before_each` and `after_each` are not reported: bashx runs them.

The rule stays silent where it cannot be sure:

- on a file that runs a command whose name is built at run time (`"$cmd"`,
  `$1`, `"cmd_${action}"`, `eval "$x"`), and on the files it sources: any
  of their functions may be the one called;
- on a library (a file without a shebang) that no analysed file sources:
  its functions are an API for scripts bashq does not see.

Analyse the whole project in one run (`bashq check .`): a function called
only from a file left out looks unused.

**Fix it.** Delete the function. Version control keeps it.
