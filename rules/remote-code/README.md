[Documentation](../../docs/README.md) › [Rules](../README.md) › `remote-code`

# remote-code

| Reports | Default |
| --- | --- |
| code downloaded and run at once: curl \| bash | on, error |

## Why is this an issue?

Code is downloaded and run in one go, without being read or checked. A
compromised or spoofed server, or a download cut halfway, runs on your
machine with your rights, often root. The severity is `error`.

### Noncompliant code example

<!--
The server: a local HTTP server for the files of `web/`, at `$URL`.

```bash run requires=python3,curl
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
mkdir web
printf 'id -u >ran\n' >web/payload.sh
printf 'open("ran", "w").write("python")\n' >web/payload.py
cat >server.py <<'PY'
import functools, http.server, os
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
s = http.server.HTTPServer(("127.0.0.1", 0), functools.partial(H, directory="web"))
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()
PY
python3 server.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
URL="http://127.0.0.1:$(<port)"
```
-->

```bash file=install.sh
#!/usr/bin/env bash
set -euo pipefail
curl -fsSL "$1" | bash
```

The server sends `id -u >ran`: it runs at once, as the user who ran the
script.

```console requires=python3,curl
$ bashq check --rule remote-code install.sh
install.sh:3:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]

✗ 1 issue: remote-code 1 (1 file, 0 functions)
$ cat web/payload.sh
id -u >ran
$ bash install.sh "$URL/payload.sh"; echo "exit status: $?"
exit status: 0
$ [[ $(<ran) == "$(id -u)" ]] && echo "ran with the caller's user id"
ran with the caller's user id
```

A download cut halfway runs its first half. The full script is
`rm -rf ./build/cache`; this server sends its first 14 bytes,
`rm -rf ./build`, then closes the connection:

<!--
```bash run requires=python3,curl
cat >cut.py <<'PY'
import os, socket
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen(1)
open("cut.tmp", "w").write(str(s.getsockname()[1]))
os.rename("cut.tmp", "cut")
c, _ = s.accept()
c.recv(65536)
body = b"rm -rf ./build/cache\n"
c.sendall(b"HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n" % len(body) + body[:14])
c.close()
PY
python3 cut.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f cut ]] && break; sleep 0.1; done
CUT="http://127.0.0.1:$(<cut)/install.sh"
```
-->

```console requires=python3,curl
$ mkdir -p build/cache build/release
$ bash install.sh "$CUT" 2>/dev/null; echo "exit status: $?"
exit status: 18
$ ls -d build 2>/dev/null || echo "build is gone, release included"
build is gone, release included
```

curl reports the cut (18, a partial file), but `bash` has run what came.

## How to fix it

Download to a file, check its checksum or signature, then run it. The
`|| exit 1` stops the script on a wrong checksum even without `set -e`.

### Compliant solution

```bash file=install.sh
#!/usr/bin/env bash
set -euo pipefail
url="$1" expected_sha256="$2"
curl -fsSLo install.sh.download "$url"
echo "${expected_sha256}  install.sh.download" | sha256sum -c - >/dev/null || exit 1
bash install.sh.download
```

The checksum is the one of the script as published. The script runs it;
once the server sends something else, the check fails and nothing runs:

```console requires=python3,curl
$ sum=$(sha256sum web/payload.sh | cut -d' ' -f1)
$ bashq check --rule remote-code install.sh
✓ No issues (1 file, 0 functions)
$ rm -f ran && bash install.sh "$URL/payload.sh" "$sum"; echo "exit status: $?"
exit status: 0
$ ls ran
ran
$ rm ran && printf 'id -u >ran; echo tampered >>ran\n' >web/payload.sh
$ bash install.sh "$URL/payload.sh" "$sum" 2>/dev/null; echo "exit status: $?"
exit status: 1
$ ls ran 2>/dev/null || echo "nothing ran"
nothing ran
```

Without `set -e`, the `|| exit 1` is what stops the script: removed, the
tampered file runs.

```console requires=python3,curl
$ grep -v '^set -euo' install.sh | bash -s "$URL/payload.sh" "$sum" 2>/dev/null; ls ran 2>/dev/null || echo "nothing ran"
nothing ran
$ grep -v '^set -euo' install.sh | sed 's/ || exit 1//' | bash -s "$URL/payload.sh" "$sum" 2>/dev/null; tail -n 1 ran
tampered
```

## What bashq reports

- `curl … | bash`, `wget -O- … | sudo sh -s -- --yes`, through other
  stages too (`curl … | tee log | bash`), or into an interpreter reading
  its standard input (`| python3 -`);
- `bash <(curl …)`, `bash < <(curl …)`, `source <(curl …)`,
  `. <(wget -O- …)`;
- `eval "$(curl …)"`, `sh -c "$(curl …)"`.

```bash file=forms.sh
#!/usr/bin/env bash
curl -fsSL "$1" | bash
wget -O- "$1" | sudo sh -s -- --yes
curl -fsSL "$1" | tee install.log | bash
curl -fsSL "$1" | python3 -
bash <(curl -fsSL "$1")
bash < <(curl -fsSL "$1")
source <(curl -fsSL "$1")
. <(wget -O- "$1")
eval "$(curl -fsSL "$1")"
sh -c "$(curl -fsSL "$1")"
```

```console
$ bashq check --rule remote-code forms.sh
forms.sh:2:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:3:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:4:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:5:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:6:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:7:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:8:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:9:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:10:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
forms.sh:11:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]

✗ 10 issues: remote-code 10 (1 file, 0 functions)
```

Each of them runs the downloaded code (the forms with `wget` and `sudo`
are only shown with bashq):

```console requires=python3,curl
$ printf 'id -u >ran\n' >web/payload.sh
$ while IFS= read -r form; do
>   rm -f ran
>   bash -c "$form" _ "$URL/payload.sh" >/dev/null
>   [[ -f ran ]] && echo "ran: $form"
> done < <(grep -v -e wget -e python3 forms.sh | tail -n +2)
ran: curl -fsSL "$1" | bash
ran: curl -fsSL "$1" | tee install.log | bash
ran: bash <(curl -fsSL "$1")
ran: bash < <(curl -fsSL "$1")
ran: source <(curl -fsSL "$1")
ran: eval "$(curl -fsSL "$1")"
ran: sh -c "$(curl -fsSL "$1")"
$ rm -f ran && bash -c 'curl -fsSL "$1" | python3 -' _ "$URL/payload.py"; cat ran; echo
python
```

## What is not reported

Downloading to a file and running that file, `curl … | jq`,
`curl … | python3 -m json.tool`, or `| bash -c '…'`, which does not run its
input.

```bash file=quiet.sh
#!/usr/bin/env bash
curl -fsSLo install.sh "$url"
bash install.sh
curl -fsSL "$url" | jq .
curl -fsSL "$url" | python3 -m json.tool
curl -fsSL "$url" | bash -c 'cat >install.sh'
```

```console
$ bashq check --rule remote-code quiet.sh
✓ No issues (1 file, 0 functions)
$ rm -f ran && printf 'touch ran\n' | bash -c 'echo "not read"'; ls ran 2>/dev/null || echo "nothing ran"
not read
nothing ran
```

## Resources

- [curl: `--fail`](https://curl.se/docs/manpage.html#-f)
- [GNU coreutils: sha256sum](https://www.gnu.org/software/coreutils/manual/html_node/sha2-utilities.html)
