[Documentation](../../docs/README.md) › [Rules](../README.md) › `formatting`

# formatting

| Reports | Default |
| --- | --- |
| the code is not formatted like shfmt formats it | on, indent 2, note |

## Why is this an issue?

The file is not formatted the way [shfmt](https://github.com/mvdan/sh)
formats it. Bash runs any layout alike, so this is a convention, not a
bug: one layout, applied by a tool, ends the discussions about style in
reviews, and keeps the diff of a change to the lines it changes.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Backs up the database.
set -euo pipefail
if true
then
    echo "backing up"
fi
echo "done"
```

bashq reports it, here in `backup.sh`:

```text
backup.sh:4 note file is not formatted like shfmt formats it (3 lines differ from here): run shfmt -i 2 -w backup.sh [formatting]
```

## How to fix it

Run the command of the message, `shfmt -i 2 -w <file>`, and commit the
result on its own, so the diff of the next change stays readable. Run on
the noncompliant example, it writes exactly the compliant solution below,
which prints the same `backing up` and `done`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Backs up the database.
set -euo pipefail
if true; then
  echo "backing up"
fi
echo "done"
```

## What bashq reports

bashq prints the syntax tree with the printer of shfmt (the same library,
comments kept) and compares the result with the file. One finding per
file, on the first line that differs, however many lines differ. The count
is the size of the range between the first and the last differing lines,
once the lines the file and the formatted text share at their start and
end are set aside: above, lines 4 to 6 of the file (`then` joins the `if`
line, and `echo` is reindented), 3 lines.

The `indent` option is the indentation shfmt uses: a number of spaces
(default `2`, as `shfmt -i 2`), or `tab` (or `0`) for tabs, as plain
`shfmt`. Any other value turns the rule off.

```yaml
rules:
  formatting:
    options: {indent: tab}
```

With tabs, the compliant solution above is reported on its line 5, the
only one indented with spaces, and the message asks for plain `shfmt`:

```text
backup.sh:5 note file is not formatted like shfmt formats it (1 line differs from here): run shfmt -w backup.sh [formatting]
```

A script whose blocks are indented with tabs passes.

## What is not reported

A missing final line feed alone: that is
[`final-newline`](../final-newline/README.md)'s finding.

## Resources

- [shfmt](https://github.com/mvdan/sh): its options, `-i` among
  them
- [Google shell style guide: formatting](https://google.github.io/styleguide/shellguide.html#formatting)
