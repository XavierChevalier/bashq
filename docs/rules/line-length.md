[Documentation](../README.md) › [Rules](README.md) › `line-length`

# line-length

| Reports | Default |
| --- | --- |
| a line is too wide to read without scrolling | on, max 100 |

A line is wider than the max, in characters (Unicode characters, not
bytes; a tab counts 1). The default of 100 is
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)'s:
a line you can read without scrolling, and two files side by side on one
screen. Each long line is a finding, attributed to the function it is in.

```text
deploy.sh:31:101 warning line is 117 characters long (max 100) [line-length]
```

Unlike the other measures, width is read on the text: every line counts,
comments, strings and heredoc bodies included, since a reader has to scroll
them all the same. Where long lines are the point (generated files,
templates, a heredoc that must stay as it is), exclude the paths:

```yaml
rules:
  line-length:
    exclude: ["templates", "*.generated.sh"]
```

`line-length` is a [count rule](../baseline.md) with a max: a baseline row
holds the number of long lines tolerated in a function, not the widest one.
A row keyed on the widest line would let a function gain long lines as long
as each stays under the widest, and the ratchet would only notice when that
one line is shortened. A count fails on every new long line, and turns stale
as soon as one is fixed.

**Fix it.** Break the command at its arguments with `\`, one option per
line; move a long pipeline's stages to their own lines after `|`; give a
long string a variable, or build it with `printf`.
