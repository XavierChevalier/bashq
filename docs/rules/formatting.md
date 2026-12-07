[Documentation](../README.md) › [Rules](README.md) › `formatting`

# formatting

| Reports | Default |
| --- | --- |
| the code is not formatted like shfmt formats it | on, indent 2, note |

The file is not formatted the way [shfmt](https://github.com/mvdan/sh)
formats it. bashq prints the syntax tree with the printer of shfmt (the
same library, comments kept) and compares the result with the file.

```text
backup.sh:18 note file is not formatted like shfmt formats it (4 lines differ from here): run shfmt -i 2 -w backup.sh [formatting]
```

One finding per file, on the first line that differs. The count is the
size of the range between the first and the last differing lines, once the
lines the file and the formatted text share at their start and end are set
aside. A missing final line feed alone is not reported here: that is
[`final-newline`](final-newline.md).

The `indent` option is the indentation shfmt uses: a number of spaces
(default `2`, as `shfmt -i 2`), or `tab` (or `0`) for tabs, as plain
`shfmt`. Any other value turns the rule off.

```yaml
rules:
  formatting:
    options: {indent: tab}
```

**Fix it.** Run the command of the message, `shfmt -i 2 -w <file>`, and
commit the result on its own, so the diff of the next change stays
readable.
