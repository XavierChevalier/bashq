[Documentation](../../docs/README.md) › [Rules](../README.md) › `final-newline`

# final-newline

| Reports | Default |
| --- | --- |
| a file does not end with a line feed | on, note |

## Why is this an issue?

For POSIX, a line ends with a line feed: the text after the last one is an
incomplete line. Tools that read lines lose it. `wc -l` counts one line
fewer, a `while read` loop skips the last line, and the next edit that adds
a line at the end shows a change on a line nobody touched.

### Noncompliant code example

```bash file=backup.sh
#!/usr/bin/env bash
echo "backing up"
tar -czf backup.tgz data
```

<!--
A file block always ends with a line feed: take it away.

```bash run
printf '%s' "$(<backup.sh)" >backup.tmp && mv backup.tmp backup.sh
```
-->

The file stops right after `data`, with no line feed: the `echo` that
follows `tail` prints on the same line.

```console
$ tail -n 1 backup.sh; echo " <- end of the file"
tar -czf backup.tgz data <- end of the file
$ bashq check --rule final-newline backup.sh
backup.sh:1 note file does not end with a line feed: add one [final-newline]

✗ 1 issue: final-newline 1 (1 file, 0 functions)
$ wc -l <backup.sh
2
$ while IFS= read -r line; do echo "read: $line"; done <backup.sh
read: #!/usr/bin/env bash
read: echo "backing up"
```

An edit adds a line at the end; the editor has to end the last line first,
so the diff shows the `tar` line as changed (`-` removed, `+` added):

```console
$ { cat backup.sh; printf '\necho done\n'; } >backup.sh.new
$ diff backup.sh backup.sh.new | grep '^[<>]' | tr '<>' '-+'
- tar -czf backup.tgz data
+ tar -czf backup.tgz data
+ echo done
```

## How to fix it

Add a line feed after the last line. Most editors can do it on save
(`insert_final_newline = true` in `.editorconfig`).

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
echo "backing up"
tar -czf backup.tgz data
```

```console
$ bashq check --rule final-newline backup.sh
✓ No issues (1 file, 0 functions)
$ wc -l <backup.sh
3
$ while IFS= read -r line; do echo "read: $line"; done <backup.sh
read: #!/usr/bin/env bash
read: echo "backing up"
read: tar -czf backup.tgz data
$ { cat backup.sh; printf 'echo done\n'; } >backup.sh.new
$ diff backup.sh backup.sh.new | grep '^[<>]' | tr '<>' '-+'
+ echo done
```

## What bashq reports

A file whose last byte is not a line feed, once per file, on line 1.

## What is not reported

An empty file: it has no line to lose.

```console
$ : >empty.sh
$ bashq check --rule final-newline empty.sh
✓ No issues (1 file, 0 functions)
$ wc -l <empty.sh
0
```

## Resources

- [POSIX: definition of a line](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap03.html#tag_03_206):
  "A sequence of zero or more non-<newline> characters plus a terminating
  <newline> character."
- [Bash manual: `read`](https://www.gnu.org/software/bash/manual/bash.html#index-read):
  the exit status is non-zero when end-of-file is encountered.
