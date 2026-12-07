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

`backup.sh`, whose last byte is the `a` of `data`, with no line feed after
it:

```bash
#!/usr/bin/env bash
echo "backing up"
tar -czf backup.tgz data
```

`wc -l` counts 2 lines in it, and a `while IFS= read -r line` loop reads
the first two lines only: `read` meets the end of the file before a line
feed and fails, so the `tar` line never reaches the body. When an edit adds
`echo done` at the end, the editor first has to end the `tar` line, so the
diff shows that line as removed and added again, beside the new one.

```text
backup.sh:1 note file does not end with a line feed: add one [final-newline]
```

## How to fix it

Add a line feed after the last line. Most editors can do it on save
(`insert_final_newline = true` in `.editorconfig`).

### Compliant solution

The same lines, the last one ended by a line feed:

```bash
#!/usr/bin/env bash
echo "backing up"
tar -czf backup.tgz data
```

`wc -l` counts 3 lines, the `while read` loop reads all three, and adding
`echo done` at the end shows a diff of that one line.

## What bashq reports

A file whose last byte is not a line feed, once per file, on line 1.

## What is not reported

An empty file: it has no line to lose (`wc -l` counts 0).

## Resources

- [POSIX: definition of a line](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap03.html#tag_03_206):
  "A sequence of zero or more non-<newline> characters plus a terminating
  <newline> character."
- [Bash manual: `read`](https://www.gnu.org/software/bash/manual/bash.html#index-read):
  the exit status is non-zero when end-of-file is encountered.
