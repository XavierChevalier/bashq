[Documentation](../README.md) › [Rules](README.md) › `read-without-ifs`

# read-without-ifs

| Reports | Default |
| --- | --- |
| while read without IFS= trims the lines | on |

`while read` into one variable without `IFS=`: `read` trims the blanks at
both ends of every line.

```text
import.sh:14:7 warning read trims the blanks around each line: write while IFS= read -r line [read-without-ifs]
```

Only `read` in the condition of a `while` loop, reading one variable, is
reported. With several variables (`read -r key value`), splitting on `IFS`
is the point; `read -a` splits into an array on purpose. A missing `-r`
is ShellCheck's (SC2162).

**Fix it.** `while IFS= read -r line; do`.
