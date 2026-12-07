[Documentation](../README.md) › [Rules](README.md) › `file-complexity`

# file-complexity

| Reports | Default |
| --- | --- |
| the cognitive complexity of a whole file is too high | on, max 200 |

The [cognitive complexity](../metrics.md#cognitive-complexity) of a whole
file, its functions and its top level added up, is over the max (default
200). The finding is on line 1, for the whole file.

```text
tool.sh:1 warning file has a cognitive complexity of 240 in total: split it into libraries (max 200) [file-complexity]
```

Every function can be under `cognitive-complexity`'s max and the file still
be too much to hold in mind.

**Fix it.** Split the file into libraries by topic, sourced by the script.
