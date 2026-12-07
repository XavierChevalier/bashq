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

<!--
A stand-in server on 127.0.0.1: it answers 404 with an error page, except
for /ok, which holds the file.

```bash run requires=python3,curl
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
cat >server.py <<'PY'
import http.server, os
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        code = 200 if self.path == "/ok" else 404
        body = b"the file\n" if code == 200 else b"<h1>404 Not Found</h1>\n"
        self.send_response(code)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *a): pass
s = http.server.HTTPServer(("127.0.0.1", 0), H)
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()
PY
python3 server.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export URL="http://127.0.0.1:$(<port)"
```
-->

```bash file=fetch.sh
#!/usr/bin/env bash
set -euo pipefail
curl -sS "$1" -o app.tgz
echo "downloaded"
```

The server at `$URL` has no `app.tgz`: it answers 404. curl exits 0, the
script says it downloaded the file, and `app.tgz` holds the error page:

```console requires=python3,curl
$ bashq check --rule curl-without-fail fetch.sh
fetch.sh:3:1 warning curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f) [curl-without-fail]

✗ 1 issue: curl-without-fail 1 (1 file, 0 functions)
$ bash fetch.sh "$URL/app.tgz"; echo "exit status: $?"
downloaded
exit status: 0
$ cat app.tgz
<h1>404 Not Found</h1>
```

The error page also becomes what `$( … )` captures, and what goes down a
pipe, `pipefail` or not, or into a redirection:

```console requires=python3,curl
$ body=$(curl -sS "$URL/app.tgz"); echo "exit status: $?, got: $body"
exit status: 0, got: <h1>404 Not Found</h1>
$ bash -o pipefail -c 'curl -sS "$URL/app.tgz" | cat'; echo "exit status: $?"
<h1>404 Not Found</h1>
exit status: 0
$ curl -sS "$URL/page.html" >page.html; echo "exit status: $?"; cat page.html
exit status: 0
<h1>404 Not Found</h1>
```

## How to fix it

Add `--fail` (`-f`): on an HTTP error of 400 or more, curl exits 22 and
writes nothing to standard output nor to the file of `-o`. Add
`--show-error` (`-S`) with `-s`, to keep the error message.
`--fail-with-body` fails the same way, and still writes the page, for a
script that wants to show it.

### Compliant solution

```bash file=fetch.sh
#!/usr/bin/env bash
set -euo pipefail
curl -fsSL "$1" -o app.tgz
echo "downloaded"
```

```console requires=python3,curl
$ bashq check --rule curl-without-fail fetch.sh
✓ No issues (1 file, 0 functions)
$ rm -f app.tgz; bash fetch.sh "$URL/app.tgz"; echo "exit status: $?"
curl: (22) …404…
exit status: 22
$ ls app.tgz 2>/dev/null || echo "no app.tgz"
no app.tgz
```

A file that is there still downloads:

```console requires=python3,curl
$ bash fetch.sh "$URL/ok"; echo "exit status: $?"; cat app.tgz
downloaded
exit status: 0
the file
```

`-f` among other short options, and `--fail-with-body`, fail too; the
second keeps the page:

```console requires=python3,curl
$ curl -sf "$URL/app.tgz"; echo "exit status: $?"
exit status: 22
$ curl -s --fail-with-body "$URL/app.tgz"; echo "exit status: $?"
<h1>404 Not Found</h1>
exit status: 22
```

## What bashq reports

`curl` without `--fail` when its output is used: piped, captured by
`$( … )`, or written with `-o`, `-O`, `--output` or a redirection.

`-f` counts in combined options (`-fsSL`, `-sf`), and so does
`--fail-with-body`:

```bash file=combined.sh
body=$(curl -sf "$1")
curl -sS --fail-with-body "$1" -o page.html
```

```console
$ bashq check --rule curl-without-fail combined.sh
✓ No issues (1 file, 0 functions)
```

`--fail-early` alone does not: it stops a run of several transfers at the
first that fails, and without `--fail` an HTTP error is not a failure. The
value of an option is not read as options: in `-ofile.html`, the `f` is
part of the file name.

```bash file=early.sh
curl -sS --fail-early "$1" -o app.tgz
curl -sS -ofile.html "$1"
```

```console
$ bashq check --rule curl-without-fail early.sh
early.sh:1:1 warning curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f) [curl-without-fail]
early.sh:2:1 warning curl exits 0 on an HTTP error and its error page becomes the output: add --fail (-f) [curl-without-fail]

✗ 2 issues: curl-without-fail 2 (1 file, 0 functions)
```

```console requires=python3,curl
$ curl -sS --fail-early "$URL/app.tgz" -o app.tgz; echo "exit status: $?"; cat app.tgz
exit status: 0
<h1>404 Not Found</h1>
$ curl -sS -ofile.html "$URL/app.tgz"; echo "exit status: $?"; cat file.html
exit status: 0
<h1>404 Not Found</h1>
```

## What is not reported

- `curl` whose status is checked by hand with `-w '%{http_code}'`: the
  script reads the HTTP status itself;
- `curl` printing to the terminal, where a person reads the error page;
- a `curl` the file replaces: a function of the same name, or a bashx mock
  (`mock curl`, `test::mock_command curl`) in a test file.

```bash file=by-hand.sh
code=$(curl -s -o /dev/null -w '%{http_code}' "$1")
curl "$1"
```

```console
$ bashq check --rule curl-without-fail by-hand.sh
✓ No issues (1 file, 0 functions)
```

```console requires=python3,curl
$ code=$(curl -s -o /dev/null -w '%{http_code}' "$URL/app.tgz"); echo "HTTP status: $code, exit status: $?"
HTTP status: 404, exit status: 0
```

## Resources

- [curl manual: `--fail`](https://curl.se/docs/manpage.html#-f)
  and [`--fail-with-body`](https://curl.se/docs/manpage.html#--fail-with-body)
