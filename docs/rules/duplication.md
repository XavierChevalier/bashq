[Documentation](../README.md) › [Rules](README.md) › `duplication`

# duplication

| Reports | Default |
| --- | --- |
| a block of code is a copy of another one | on |

A block of at least 15 commands and keywords, spanning at least 10 lines,
appears elsewhere ([how copies are found](../metrics.md#duplicated-lines)). The
finding is on the later copy and names the earlier one. SARIF and Sonar
reports carry it as a related location.

```text
rollback.sh:9 warning 25 lines duplicate deploy.sh:52-76 [duplication]
```

A block found in three places is reported once for each pair of copies.
`bashq duplicates` lists every block.

**Fix it.** Move the code to a function in a library both scripts source.
