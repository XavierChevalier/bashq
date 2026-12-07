[Documentation](../README.md) › [Rules](README.md) › `final-newline`

# final-newline

| Reports | Default |
| --- | --- |
| a file does not end with a line feed | on, note |

The file does not end with a line feed. `wc -l` counts one line fewer,
`while read` skips the last line, and the next edit shows a change on a
line nobody touched. An empty file is fine.

```text
backup.sh:1 note file does not end with a line feed: add one [final-newline]
```

**Fix it.** Add a line feed after the last line; most editors can do it on
save.
