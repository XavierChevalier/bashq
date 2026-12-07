[Documentation](../../docs/README.md) › [Rules](../README.md) › `indentation`

# indentation

| Reports | Default |
| --- | --- |
| a line is not indented with the configured width | on, indent 2, note |

## Why is this an issue?

Lines are not indented with the configured unit: by default 2 spaces, as
in [Google's shell style guide](https://google.github.io/styleguide/shellguide.html#indentation).
Bash runs any indentation alike, so this is a convention, not a bug: an
indentation that changes from block to block, or mixes tabs and spaces,
hides the structure of the code, and a tab shows as 2, 4 or 8 columns
depending on the editor.

### Noncompliant code example

The function is indented with 3 spaces, and line 10 with a tab:

```bash
#!/usr/bin/env bash
# Backs up the database.
backup() {
   echo "dumping"
   if true; then
      echo "compressing"
   fi
}
if true; then
	backup
fi
```

bashq reports the function and the code outside it, here in `backup.sh`:

```text
backup.sh:4:1 note 3 lines are not indented with 2 spaces [indentation]
backup.sh:10:1 note 1 line is not indented with 2 spaces [indentation]
```

## How to fix it

Let [`formatting`](../formatting/README.md)'s shfmt reindent the file with the same
width: `shfmt -i 2 -w <file>`. Run on the noncompliant example, it writes
exactly the compliant solution below, which prints the same `dumping` and
`compressing`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Backs up the database.
backup() {
  echo "dumping"
  if true; then
    echo "compressing"
  fi
}
if true; then
  backup
fi
```

## What bashq reports

A line is wrong when its indentation holds a tab (in space mode) or a space
(in tab mode), or when its width is not a multiple of the unit. One finding
per function, and one for the code outside functions, on its first wrong
line, with the number of wrong lines.

The `indent` option takes a number of spaces (default `2`) or `tab` (or
`0`). Any other value turns the rule off.

```yaml
rules:
  indentation:
    options: {indent: tab}
```

With tabs, the compliant solution above is reported:

```text
backup.sh:4:1 note 4 lines are not indented with tabs [indentation]
backup.sh:10:1 note 1 line is not indented with tabs [indentation]
```

## What is not reported

- blank lines, even when they hold blanks;
- data: heredoc bodies and the lines of a quoted string over several
  lines, whose blanks belong to the text;
- continuation lines, after a line that ends with `\`, `|`, `&&` or `||`,
  which are often aligned with what they continue.

Nothing is reported in the script below, even when its blank line 13 holds
3 spaces:

```bash
#!/usr/bin/env bash
# Prints a report whose lines start with blanks.
report() {
  cat <<EOF
   three spaces
	a tab
EOF
  echo "first line
   three spaces"
  tar -czf /dev/null \
     --exclude=cache . 2>/dev/null ||
     echo "no tar"

  echo "end"
}
report
```

Bash prints the leading blanks of a heredoc body and of a quoted string:
the script prints `   three spaces`, a tab and `a tab`, `first line`,
`   three spaces` and `end`, so reindenting those lines would change what
it prints. shfmt reindents the code and leaves the data alone: the script
it writes prints the same.

## Resources

- [Google shell style guide: indentation](https://google.github.io/styleguide/shellguide.html#indentation)
- [shfmt](https://github.com/mvdan/sh)
