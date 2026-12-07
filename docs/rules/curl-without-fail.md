[Documentation](../README.md) › [Rules](README.md) › `curl-without-fail`

# curl-without-fail

| Reports | Default |
| --- | --- |
| curl without --fail: an HTTP error passes | on |

`curl` without `--fail` when its output is used: piped, captured by
`$( … )`, or written with `-o`, `-O`, `--output` or a redirection. Without
`--fail`, an HTTP error (404, 500) still exits 0, and the error page
becomes the output: the script carries on with it, or saves it as the
file it downloaded.

```text
fetch.sh:4:8 warning curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f) [curl-without-fail]
```

`-f` counts in combined options (`-fsSL`, `-sf`), and so does
`--fail-with-body`. `--fail-early` alone does not: it stops a run of
several transfers at the first that fails, and without `--fail` an HTTP
error is not a failure. The value of an option (`-o file`, `-ofile`) is
not read as options. Not reported: `curl` whose
status is checked by hand with `-w '%{http_code}'`, and `curl` printing to
the terminal.

Neither is a `curl` the file replaces: a function of the same name, or a
bashx mock (`mock curl`, `test::mock_command curl`) in a test file.

**Fix it.** `curl -fsSL "$url" -o app.tgz`.
