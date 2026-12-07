[Documentation](../../docs/README.md) › [Rules](../README.md) › `curl-without-fail`

# curl-without-fail

| Reports | Default |
| --- | --- |
| curl without --fail: an HTTP error passes | on |

## Why is this an issue?

Without `--fail`, curl treats an HTTP error (404, 500) as a transfer that
worked: it exits 0, and the error page the server sent becomes its output.
A script that pipes the output, captures it with `$( … )` or saves it to a
file carries on with the error page as if it were the data, and `set -e`
or `pipefail` cannot stop it: nothing failed.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
curl -sS "$1" -o app.tgz
echo "downloaded"
```

When the server has no `app.tgz` and answers 404, curl exits 0, the
script prints `downloaded` and exits 0, and `app.tgz` holds the error
page. bashq reports the call:

```text
fetch.sh:3:1 warning curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f) [curl-without-fail]
```

The error page is just as well what `$( … )` captures, what goes down a
pipe, `pipefail` or not, and what a redirection writes to its file: each
time with a status of 0.

## How to fix it

Add `--fail` (`-f`): on an HTTP error of 400 or more, curl exits 22 and
writes nothing to standard output nor to the file of `-o`. Add
`--show-error` (`-S`) with `-s`, to keep the error message.
`--fail-with-body` fails the same way, and still writes the page, for a
script that wants to show it.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
curl -fsSL "$1" -o app.tgz
echo "downloaded"
```

On the 404, curl prints its error message to standard error and exits 22,
`set -e` stops the script with that status before `downloaded`, and no
`app.tgz` is written. A file that is there still downloads, and the script
prints `downloaded`.

`-f` among other short options (`curl -sf`) fails the same way, with 22
and nothing on standard output; `--fail-with-body` exits 22 too, and
still prints the error page.

## What bashq reports

`curl` without `--fail` when its output is used: piped, captured by
`$( … )`, or written with `-o`, `-O`, `--output` or a redirection.

`-f` counts in combined options (`-fsSL`, `-sf`), and so does
`--fail-with-body`; bashq reports neither line below:

```bash
body=$(curl -sf "$1")
curl -sS --fail-with-body "$1" -o page.html
```

`--fail-early` alone does not count: it stops a run of several transfers
at the first that fails, and without `--fail` an HTTP error is not a
failure, so curl still exits 0 and saves the error page. The value of an
option is not read as options: in `-ofile.html`, the `f` is part of the
file name, and the error page lands in `file.html` with a status of 0.
bashq reports both lines:

```bash
curl -sS --fail-early "$1" -o app.tgz
curl -sS -ofile.html "$1"
```

## What is not reported

- `curl` whose status is checked by hand with `-w '%{http_code}'`: the
  script reads the HTTP status itself (curl prints `404` and exits 0);
- `curl` printing to the terminal, where a person reads the error page;
- a `curl` the file replaces: a function of the same name, or a bashx mock
  (`mock curl`, `test::mock_command curl`) in a test file.

```bash
code=$(curl -s -o /dev/null -w '%{http_code}' "$1")
curl "$1"
```

## Resources

- [curl manual: `--fail`](https://curl.se/docs/manpage.html#-f)
  and [`--fail-with-body`](https://curl.se/docs/manpage.html#--fail-with-body)
