[Documentation](../../docs/README.md) › [Rules](../README.md) › `trailing-whitespace`

# trailing-whitespace

| Reports | Default |
| --- | --- |
| a line ends with blanks | on, note |

## Why is this an issue?

A line ends with spaces or tabs. Bash ignores them at the end of code, so
this is a convention, not a bug: they are invisible, and every editor that
strips them on save turns a one-line change into a diff of the whole file.

### Noncompliant code example

The blanks cannot be seen in a page: the script below is shown as
`sed -n l` prints it, each line end as `$` and a tab as `\t`. Line 2 ends
with two spaces, line 3 with three spaces and line 4 with a tab.

```text
#!/usr/bin/env bash$
# Backs up the database.  $
echo "backup done"   $
echo "bye"\t$
```

bashq reports each of these lines, here in `backup.sh`:

```text
backup.sh:2:25 note line ends with blanks: remove them [trailing-whitespace]
backup.sh:3:19 note line ends with blanks: remove them [trailing-whitespace]
backup.sh:4:11 note line ends with blanks: remove them [trailing-whitespace]
```

The script runs the same with or without them: it prints `backup done`,
then `bye`.

## How to fix it

Configure the editor to strip trailing blanks, or run
`sed -i 's/[[:blank:]]*$//' <file>` (GNU sed; BSD sed wants `-i ''`)
outside heredocs. Run on the noncompliant example, this `sed` writes
exactly the compliant solution below.

### Compliant solution

```bash
#!/usr/bin/env bash
# Backs up the database.
echo "backup done"
echo "bye"
```

## What bashq reports

One finding per line, at its first trailing blank, comments included.

## What is not reported

Blanks inside data: a heredoc body, or the end of a line inside a quoted
string over several lines. Bash prints them: they are part of the text,
not of the layout. In the script below, shown as `sed -n l` prints it,
lines 4 and 6 end with two spaces; bashq reports neither, and the script
prints `name  `, `first  ` and `second`, the blanks kept.

```text
#!/usr/bin/env bash$
# Prints a table whose cells end with blanks.$
cat <<EOF$
name  $
EOF$
echo "first  $
second"$
```

This is why the `sed` of the fix is for code outside heredocs: run on this
file, it removes those blanks too, and the script then prints `name`,
`first` and `second` without them.

A carriage return alone, in a file with CRLF line ends, is not a blank:
neither bashq nor `[[:blank:]]` takes it for one, and the `sed` leaves it.

## Resources

- [POSIX: Locale, the `blank` class of LC_CTYPE](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap07.html):
  space and tab
