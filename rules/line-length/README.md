[Documentation](../../docs/README.md) › [Rules](../README.md) › `line-length`

# line-length

| Reports | Default |
| --- | --- |
| a line is too wide to read without scrolling | on, max 100 |

## Why is this an issue?

A line wider than the window is read by scrolling sideways, and the end of
it, often the argument that matters, is the part nobody sees in a review.
The default of 100 characters is
[TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md)'s:
a line you can read without scrolling, and two files side by side on one
screen. The rule makes no claim about what bash does; it bounds a width.

### Noncompliant code example

```bash file=deploy.sh
#!/usr/bin/env bash
deploy() {
  rsync --archive --compress --delete --exclude .git --exclude node_modules ./build/ "$1:/srv/app/releases/$2/public"
}
```

<!--
A stand-in for rsync that prints its arguments.

```bash run
mkdir -p bin
printf '#!/bin/sh\nprintf "<%%s>" "$@"; echo\n' >bin/rsync
chmod +x bin/rsync
PATH="$PWD/bin:$PATH"
```
-->

The destination, the argument a reviewer needs to check, is past the
100th column. With `rsync` replaced by a stand-in that prints its
arguments:

```console
$ bashq check --rule line-length deploy.sh
deploy.sh:3:101 warning line is 117 characters long (max 100) [line-length]

✗ 1 issue: line-length 1 (1 file, 1 function)
$ bash -c 'source deploy.sh; deploy web1 1.2'
<--archive><--compress><--delete><--exclude><.git><--exclude><node_modules><./build/><web1:/srv/app/releases/1.2/public>
```

## How to fix it

Break the command at its arguments with `\`, one option or a group of
options per line; move a long pipeline's stages to their own lines after
`|`; give a long string a variable, or build it with `printf`.

### Compliant solution

The same command on three lines; bash passes it the same arguments:

```bash file=deploy.sh
#!/usr/bin/env bash
deploy() {
  rsync --archive --compress --delete \
    --exclude .git --exclude node_modules \
    ./build/ "$1:/srv/app/releases/$2/public"
}
```

```console
$ bashq check --rule line-length deploy.sh
✓ No issues (1 file, 1 function)
$ bash -c 'source deploy.sh; deploy web1 1.2'
<--archive><--compress><--delete><--exclude><.git><--exclude><node_modules><./build/><web1:/srv/app/releases/1.2/public>
```

## What bashq reports

A line wider than the max, in characters: 100 pass, 101 are reported. The
finding is on the line, at the column of the first character over the max.
(`printf 'a%.0s' $(seq 93)` prints 93 `a`.)

```console
$ printf 'echo "%s"\n' "$(printf 'a%.0s' $(seq 93))" >at.sh
$ bashq check --rule line-length at.sh
✓ No issues (1 file, 0 functions)
$ printf 'echo "%s"\n' "$(printf 'a%.0s' $(seq 94))" >over.sh
$ bashq check --rule line-length over.sh
over.sh:1:101 warning line is 101 characters long (max 100) [line-length]

✗ 1 issue: line-length 1 (1 file, 0 functions)
```

The width is in Unicode characters, not bytes; a tab counts 1; the `\r` of
a Windows line end does not count. These lines of 100 characters pass:

```console
$ printf 'echo "%s"\n' "$(printf 'é%.0s' $(seq 93))" >accents.sh
$ LC_ALL=C awk '{ print length($0), "bytes" }' accents.sh
193 bytes
$ printf '\techo "%s"\n' "$(printf 'a%.0s' $(seq 92))" >tab.sh
$ printf 'echo "%s"\r\n' "$(printf 'a%.0s' $(seq 93))" >crlf.sh
$ bashq check --rule line-length accents.sh tab.sh crlf.sh
✓ No issues (3 files, 0 functions)
$ printf '\techo "%s"\n' "$(printf 'a%.0s' $(seq 93))" >tab.sh
$ bashq check --rule line-length tab.sh
tab.sh:1:101 warning line is 101 characters long (max 100) [line-length]

✗ 1 issue: line-length 1 (1 file, 0 functions)
```

Unlike the other measures, width is read on the text: every line counts,
comments, strings and heredoc bodies included, since a reader has to scroll
them all the same.

```console
$ c=$(printf 'c%.0s' $(seq 99)); s=$(printf 's%.0s' $(seq 95)); h=$(printf 'h%.0s' $(seq 101))
$ printf '# %s\nmsg=%s\ncat <<EOF\n%s\nEOF\n' "$c" "'$s'" "$h" >text.sh
$ bashq check --rule line-length text.sh
text.sh:1:101 warning line is 101 characters long (max 100) [line-length]
text.sh:2:101 warning line is 101 characters long (max 100) [line-length]
text.sh:4:101 warning line is 101 characters long (max 100) [line-length]

✗ 3 issues: line-length 3 (1 file, 0 functions)
```

Each long line is a finding, attributed to the function it is in:

```console
$ a=$(printf 'a%.0s' $(seq 100))
$ printf 'f() {\n  echo %s\n  echo %s\n}\necho %s\n' "$a" "$a" "$a" >two.sh
$ bashq check --rule line-length --format json two.sh | grep '"function"'
      "function": "f",
      "function": "f",
      "function": "(top level)",
```

`line-length` is a [count rule](../../docs/baseline.md) with a max: a baseline row
holds the number of long lines tolerated in a function, not the widest one.
A row keyed on the widest line would let a function gain long lines as long
as each stays under the widest, and the ratchet would only notice when that
one line is shortened. A count fails on every new long line, and turns stale
as soon as one is fixed.

```console
$ printf 'f() {\n  echo %s\n  echo %s\n}\n' "$(printf 'a%.0s' $(seq 110))" "$a" >lib.sh
$ bashq baseline --baseline base.tsv --rule line-length lib.sh
wrote base.tsv: 1 row for 2 issues
$ grep line-length base.tsv
line-length	lib.sh	f	2
$ printf 'f() {\n  echo %s\n  echo %s\n  echo %s\n}\n' "$(printf 'a%.0s' $(seq 110))" "$a" "$(printf 'c%.0s' $(seq 96))" >lib.sh
$ bashq check --baseline base.tsv --rule line-length lib.sh; echo "exit status: $?"
lib.sh:2:101 warning line is 117 characters long (max 100) (baseline allows 2) [line-length]
lib.sh:3:101 warning line is 107 characters long (max 100) (baseline allows 2) [line-length]
lib.sh:4:101 warning line is 103 characters long (max 100) (baseline allows 2) [line-length]

✗ 3 issues: line-length 3 (1 file, 1 function)
exit status: 1
$ printf 'f() {\n  echo %s\n  echo b\n}\n' "$(printf 'a%.0s' $(seq 110))" >lib.sh
$ bashq check --baseline base.tsv --rule line-length lib.sh; echo "exit status: $?"
lib.sh:2 error f: baseline tolerates line-length at 2, the code is now at 1: lower the row (bashq baseline) [baseline-stale]

✗ 1 issue: baseline-stale 1 (1 file, 1 function; 1 baselined)
exit status: 1
```

## What is not reported

The paths excluded for the rule. Where long lines are the point (generated
files, templates, a heredoc that must stay as it is), exclude them:

```bash file=.bashq.yaml
rules:
  line-length:
    exclude: ["templates", "*.generated.sh"]
```

```console
$ mkdir -p site/templates && cd site && mv ../.bashq.yaml .
$ for f in templates/page.sh app.generated.sh app.sh; do echo "echo $a" >"$f"; done
$ bashq check --rule line-length .
app.sh:1:101 warning line is 105 characters long (max 100) [line-length]

✗ 1 issue: line-length 1 (3 files, 0 functions)
$ cd ..
```

## Resources

- [TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md),
  where the limit of 100 columns comes from.
- [Google Shell Style Guide](https://google.github.io/styleguide/shellguide.html),
  "Line Length and Long Strings": its max is 80.
