[Documentation](../README.md) › [Rules](README.md) › `function-keyword`

# function-keyword

| Reports | Default |
| --- | --- |
| function declarations mix function f, f() and function f() | on, note |

A function is declared in a style other than the one most of the project
uses. Bash accepts `f() {`, `function f {` and `function f() {`; a project
should pick one. The style that most declarations of the analysed files
use is the convention; on a tie, `f()`, which
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#function-names)
recommends.

```text
lib/net.sh:12:1 note fetch is declared as function f, the project declares functions as f() (41 of 44): use one style [function-keyword]
```

**Fix it.** Rewrite the declaration in the project's style:
`fetch() {`.
