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

```bash file=backup.sh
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

```console
$ bashq check --rule indentation backup.sh
backup.sh:4:1 note 3 lines are not indented with 2 spaces [indentation]
backup.sh:10:1 note 1 line is not indented with 2 spaces [indentation]

✗ 2 issues: indentation 2 (1 file, 1 function)
$ bash backup.sh
dumping
compressing
$ cp backup.sh reindent.sh
```

## How to fix it

Let [`formatting`](../formatting/README.md)'s shfmt reindent the file with the same
width: `shfmt -i 2 -w <file>`.

### Compliant solution

```bash file=backup.sh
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

```console
$ bashq check --rule indentation backup.sh
✓ No issues (1 file, 1 function)
$ bash backup.sh
dumping
compressing
```

shfmt, run on a copy of the first file, writes exactly that file:

```console requires=shfmt
$ shfmt -i 2 -w reindent.sh && diff reindent.sh backup.sh && bashq check --rule indentation reindent.sh
✓ No issues (1 file, 1 function)
```

## What bashq reports

A line is wrong when its indentation holds a tab (in space mode) or a space
(in tab mode), or when its width is not a multiple of the unit. One finding
per function, and one for the code outside functions, on its first wrong
line, with the number of wrong lines.

The `indent` option takes a number of spaces (default `2`) or `tab` (or
`0`). Any other value turns the rule off.

```bash file=tabs.yaml
rules:
  indentation:
    options: {indent: tab}
```

```console
$ bashq check --config tabs.yaml --rule indentation backup.sh
backup.sh:4:1 note 4 lines are not indented with tabs [indentation]
backup.sh:10:1 note 1 line is not indented with tabs [indentation]

✗ 2 issues: indentation 2 (1 file, 1 function)
```

## What is not reported

- blank lines, even when they hold blanks;
- data: heredoc bodies and the lines of a quoted string over several
  lines, whose blanks belong to the text;
- continuation lines, after a line that ends with `\`, `|`, `&&` or `||`,
  which are often aligned with what they continue.

```bash file=data.sh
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

Line 13 is made a blank line of 3 spaces, which `sed -n l` shows:

```console
$ sed -i '13s/^$/   /' data.sh && sed -n 13l data.sh
   $
$ bashq check --rule indentation data.sh
✓ No issues (1 file, 1 function)
```

Bash prints the leading blanks of a heredoc body and of a quoted string, so
reindenting them would change what the script prints:

```console
$ bash data.sh
   three spaces
	a tab
first line
   three spaces
end
```

shfmt reindents the code and leaves the data alone:

```console requires=shfmt
$ shfmt -i 2 -w data.sh && bash data.sh
   three spaces
	a tab
first line
   three spaces
end
```

## Resources

- [Google shell style guide: indentation](https://google.github.io/styleguide/shellguide.html#indentation)
- [shfmt](https://github.com/mvdan/sh)
