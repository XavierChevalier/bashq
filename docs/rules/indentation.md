[Documentation](../README.md) › [Rules](README.md) › `indentation`

# indentation

| Reports | Default |
| --- | --- |
| a line is not indented with the configured width | on, indent 2, note |

Lines are not indented with the configured unit: by default 2 spaces, as
in [Google's shell style guide](https://google.github.io/styleguide/shellguide.html#indentation).
A line is wrong when its indentation holds a tab (in space mode) or a space
(in tab mode), or when its width is not a multiple of the unit.

```text
backup.sh:27:1 note 6 lines are not indented with 2 spaces [indentation]
```

One finding per function, and one for the code outside functions, on its
first wrong line, with the number of wrong lines. Not checked:

- blank lines;
- data: heredoc bodies and the lines of a quoted string over several
  lines, whose blanks belong to the text;
- continuation lines, after a line that ends with `\`, `|`, `&&` or `||`,
  which are often aligned with what they continue.

The `indent` option takes a number of spaces (default `2`) or `tab` (or
`0`). Any other value turns the rule off.

**Fix it.** Let [`formatting`](formatting.md)'s shfmt reindent the file with
the same width.
