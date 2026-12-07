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

```bash
#!/usr/bin/env bash
deploy() {
  rsync --archive --compress --delete --exclude .git --exclude node_modules ./build/ "$1:/srv/app/releases/$2/public"
}
```

The destination, the argument a reviewer needs to check, is past the
100th column:

```text
deploy.sh:3:101 warning line is 117 characters long (max 100) [line-length]
```

## How to fix it

Break the command at its arguments with `\`, one option or a group of
options per line; move a long pipeline's stages to their own lines after
`|`; give a long string a variable, or build it with `printf`.

### Compliant solution

The same command on three lines. bash joins the lines a `\` ends, and
passes `rsync` the same arguments, in the same order; bashq reports
nothing.

```bash
#!/usr/bin/env bash
deploy() {
  rsync --archive --compress --delete \
    --exclude .git --exclude node_modules \
    ./build/ "$1:/srv/app/releases/$2/public"
}
```

## What bashq reports

A line wider than the max, in characters: 100 pass, 101 are reported. The
finding is on the line, at the column of the first character over the max:
`echo "…"` around 94 `a` is 101 characters wide.

```text
over.sh:1:101 warning line is 101 characters long (max 100) [line-length]
```

The width is in Unicode characters, not bytes; a tab counts 1; the `\r` of
a Windows line end does not count. These lines of 100 characters pass:
`echo "…"` around 93 `é`, which is 193 bytes; a tab, then `echo "…"`
around 92 `a`; `echo "…"` around 93 `a`, ended by `\r\n`. With one more
`a` after the tab, the line is 101 characters wide and reported.

Unlike the other measures, width is read on the text: every line counts,
comments, strings and heredoc bodies included, since a reader has to scroll
them all the same. In this file, the comment, the assignment and the
heredoc line are each 101 characters wide, and each is reported:

```bash
# cccc…  (99 c)
msg='ssss…'  (95 s)
cat <<EOF
hhhh…  (101 h)
EOF
```

Each long line is a finding, attributed to the function it is in: two
long lines in `f` are two findings of `f`, and one outside functions a
finding of `(top level)`.

`line-length` is a [count rule](../../docs/baseline.md) with a max: a baseline row
holds the number of long lines tolerated in a function, not the widest one.
A row keyed on the widest line would let a function gain long lines as long
as each stays under the widest, and the ratchet would only notice when that
one line is shortened. A count fails on every new long line, and turns stale
as soon as one is fixed.

A function `f` with two long lines, of 117 and 107 characters, gets a row
that tolerates 2. A third long line, of 103 characters, narrower than the
widest, fails the check with status 1, and bashq lists the three:

```text
lib.sh:2:101 warning line is 117 characters long (max 100) (baseline allows 2) [line-length]
lib.sh:3:101 warning line is 107 characters long (max 100) (baseline allows 2) [line-length]
lib.sh:4:101 warning line is 103 characters long (max 100) (baseline allows 2) [line-length]
```

With one of the two long lines fixed instead, the row is stale, and the
check fails with status 1 too:

```text
lib.sh:2 error f: baseline tolerates line-length at 2, the code is now at 1: lower the row (bashq baseline) [baseline-stale]
```

## What is not reported

The paths excluded for the rule. Where long lines are the point (generated
files, templates, a heredoc that must stay as it is), exclude them in
`.bashq.yaml`:

```yaml
rules:
  line-length:
    exclude: ["templates", "*.generated.sh"]
```

With this configuration, of three files that each hold a line of 105
characters, `templates/page.sh`, `app.generated.sh` and `app.sh`, only
`app.sh` is reported.

## Resources

- [TigerStyle](https://github.com/tigerbeetle/tigerbeetle/blob/main/docs/TIGER_STYLE.md),
  where the limit of 100 columns comes from.
- [Google Shell Style Guide](https://google.github.io/styleguide/shellguide.html),
  "Line Length and Long Strings": its max is 80.
