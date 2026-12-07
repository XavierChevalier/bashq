[Documentation](../README.md) › [Rules](README.md) › `trailing-whitespace`

# trailing-whitespace

| Reports | Default |
| --- | --- |
| a line ends with blanks | on, note |

A line ends with spaces or tabs. They are invisible, and every editor that
strips them on save turns a one-line change into a diff of the whole file.

```text
backup.sh:12:21 note line ends with blanks: remove them [trailing-whitespace]
```

One finding per line, at the first trailing blank. Comments count. Blanks
inside data do not: a heredoc body, or the end of a line inside a quoted
string over several lines. A carriage return alone (a file with CRLF line
ends) is not a blank.

**Fix it.** Configure the editor to strip trailing blanks, or run
`sed -i 's/[[:blank:]]*$//' <file>` outside heredocs.
