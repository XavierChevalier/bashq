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

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the database.
echo "backup done"
echo "bye"
```

The blanks cannot be seen in a page: the first command adds them, two
spaces, three spaces and a tab, and `sed -n l` shows each line end as `$`
and a tab as `\t`.

```console
$ sed -i '2s/$/  /; 3s/$/   /; 4s/$/\t/' backup.sh && sed -n l backup.sh
#!/usr/bin/env bash$
# Backs up the database.  $
echo "backup done"   $
echo "bye"\t$
$ bashq check --rule trailing-whitespace backup.sh
backup.sh:2:25 note line ends with blanks: remove them [trailing-whitespace]
backup.sh:3:19 note line ends with blanks: remove them [trailing-whitespace]
backup.sh:4:11 note line ends with blanks: remove them [trailing-whitespace]

✗ 3 issues: trailing-whitespace 3 (1 file, 0 functions)
$ bash backup.sh
backup done
bye
$ cp backup.sh blanks.sh
```

## How to fix it

Configure the editor to strip trailing blanks, or run
`sed -i 's/[[:blank:]]*$//' <file>` (GNU sed; BSD sed wants `-i ''`)
outside heredocs.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
# Backs up the database.
echo "backup done"
echo "bye"
```

```console
$ bashq check --rule trailing-whitespace backup.sh
✓ No issues (1 file, 0 functions)
$ bash backup.sh
backup done
bye
```

The `sed` command, run on a copy of the first file, writes exactly that
file:

```console
$ sed -i 's/[[:blank:]]*$//' blanks.sh && diff blanks.sh backup.sh && bashq check --rule trailing-whitespace blanks.sh
✓ No issues (1 file, 0 functions)
```

## What bashq reports

One finding per line, at its first trailing blank, comments included.

## What is not reported

Blanks inside data: a heredoc body, or the end of a line inside a quoted
string over several lines. Bash prints them: they are part of the text,
not of the layout.

```bash file=data.sh
#!/usr/bin/env bash
# Prints a table whose cells end with blanks.
cat <<EOF
name
EOF
echo "first
second"
```

```console
$ sed -i '4s/$/  /; 6s/$/  /' data.sh && sed -n l data.sh
#!/usr/bin/env bash$
# Prints a table whose cells end with blanks.$
cat <<EOF$
name  $
EOF$
echo "first  $
second"$
$ bashq check --rule trailing-whitespace data.sh
✓ No issues (1 file, 0 functions)
$ bash data.sh | sed -n l
name  $
first  $
second$
```

This is why the `sed` of the fix is for code outside heredocs: run on this
file, it changes what the script prints.

```console
$ sed -i 's/[[:blank:]]*$//' data.sh && bash data.sh | sed -n l
name$
first$
second$
```

A carriage return alone, in a file with CRLF line ends, is not a blank:
neither bashq nor `[[:blank:]]` takes it for one, and the `sed` leaves it.

```console
$ printf '#!/usr/bin/env bash\r\n# Says hi.\r\necho hi\r\n' >crlf.sh
$ bashq check --rule trailing-whitespace crlf.sh
✓ No issues (1 file, 0 functions)
$ grep -c '[[:blank:]]$' crlf.sh
0
$ sed -i 's/[[:blank:]]*$//' crlf.sh && sed -n 3l crlf.sh
echo hi\r$
```

## Resources

- [POSIX: Locale, the `blank` class of LC_CTYPE](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap07.html):
  space and tab
