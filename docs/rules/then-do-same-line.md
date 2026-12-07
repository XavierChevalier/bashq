[Documentation](../README.md) › [Rules](README.md) › `then-do-same-line`

# then-do-same-line

| Reports | Default |
| --- | --- |
| then or do alone on its line | on, note |

A `then` or a `do` stands on a line of its own, below its condition.
[Google's shell style guide](https://google.github.io/styleguide/shellguide.html#loops)
puts it on the line of the `if`, `elif`, `for`, `while` or `until`, after
`;`.

```text
backup.sh:14:1 note then is alone on its line: put it after the condition, `; then` [then-do-same-line]
```

Reported when the keyword is on a later line than the end of the condition
(or of the list of a `for`). A condition over several lines with `; then`
at the end of its last line is fine. The `for x in …; { …; }` form has no
`do`.

**Fix it.** `if [[ -f "${file}" ]]; then`, `for host in "$@"; do`.
