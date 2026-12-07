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

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the database.
set -euo pipefail
if true
then
    echo "backing up"
fi
echo "done"
```

```console
$ bashq check --rule formatting backup.sh
backup.sh:4 note file is not formatted like shfmt formats it (3 lines differ from here): run shfmt -i 2 -w backup.sh [formatting]

✗ 1 issue: formatting 1 (1 file, 0 functions)
$ bash backup.sh
backing up
done
$ cp backup.sh unformatted.sh
```

## How to fix it

Run the command of the message, `shfmt -i 2 -w <file>`, and commit the
result on its own, so the diff of the next change stays readable.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the database.
set -euo pipefail
if true; then
  echo "backing up"
fi
echo "done"
```

```console
$ bashq check --rule formatting backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh
backing up
done
```

The command of the message, run on a copy of the first file, writes
exactly that file:

```console requires=shfmt
$ shfmt -i 2 -w unformatted.sh && diff unformatted.sh backup.sh && bashq check --rule formatting unformatted.sh
✓ No issues (1 file, 0 functions)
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

```bash file=tabs.yaml
rules:
  formatting:
    options: {indent: tab}
```

```console
$ bashq check --config tabs.yaml --rule formatting backup.sh
backup.sh:5 note file is not formatted like shfmt formats it (1 line differs from here): run shfmt -w backup.sh [formatting]

✗ 1 issue: formatting 1 (1 file, 0 functions)
$ printf '#!/usr/bin/env bash\n# Backs up the database.\nif true; then\n\techo "backing up"\nfi\n' >tabbed.sh
$ bashq check --config tabs.yaml --rule formatting tabbed.sh
✓ No issues (1 file, 0 functions)
```

## What is not reported

A missing final line feed alone: that is
[`final-newline`](../final-newline/README.md)'s finding.

```console
$ printf '#!/usr/bin/env bash\n# Says hi.\necho hi' >no-newline.sh
$ bashq check --rule formatting no-newline.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [shfmt](https://github.com/mvdan/sh): its options, `-i` among
  them
- [Google shell style guide: formatting](https://google.github.io/styleguide/shellguide.html#formatting)
