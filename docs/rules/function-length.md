[Documentation](../README.md) › [Rules](README.md) › `function-length`

# function-length

| Reports | Default |
| --- | --- |
| a function is too long to fit on a screen | on, max 70 |

A function is longer than the max, in lines, from its name to its closing
brace. The default of 70 lines is a screen, as in
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md).

**Fix it.** Split along the comments: a comment that announces a step
("# Upload the archive") is usually the name of a function waiting to be
extracted.
