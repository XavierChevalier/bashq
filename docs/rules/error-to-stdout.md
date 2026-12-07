[Documentation](../README.md) › [Rules](README.md) › `error-to-stdout`

# error-to-stdout

| Reports | Default |
| --- | --- |
| an error message is written to standard output | on |

An error message is written to standard output, where it mixes with the
data a caller reads or pipes, instead of standard error.

```text
deploy-db.sh:17:5 warning error message written to standard output: add >&2 [error-to-stdout]
```

An `echo` or `printf` is an error message when:

- its text reads as one: it starts with `error`, `fatal`, `failed`,
  `failure`, `cannot`, `can't`, `could not`, `couldn't` or `unable to`
  (any case, as a word), or holds `error:`;
- or it comes right before an `exit` or a `return` with a non-zero status,
  in the same block: the message of a failure, `usage:` included.

Not reported: output redirected to stderr (`>&2`, `1>&2`,
`>/dev/stderr`) or elsewhere, by the command itself or around its block,
loop or function (`die() { …; } >&2`); output captured by `$( … )` or
piped; `usage:` on its own, which a `--help` rightly prints to standard
output.

**Fix it.** `echo "error: no config" >&2`, or a `die` function that
redirects once. Prefer `>&2` to `>/dev/stderr`: the latter opens the file
again, so when the caller sends standard error to a file (`2>err.log`),
each message truncates it and erases the ones before.
