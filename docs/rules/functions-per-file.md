[Documentation](../README.md) › [Rules](README.md) › `functions-per-file`

# functions-per-file

| Reports | Default |
| --- | --- |
| a file defines too many functions | on, max 30 |

A file defines more functions than the max (default 30). Nested functions
count. The finding is on line 1, for the whole file.

**Fix it.** Group the functions by what they work on, one library per
group: `lib/net.sh`, `lib/fs.sh`.
