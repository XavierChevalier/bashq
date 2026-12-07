[Documentation](../../docs/README.md) › [Rules](../README.md) › `clear-text-protocol`

# clear-text-protocol

| Reports | Default |
| --- | --- |
| a download or clone over http, ftp or telnet | on |

## Why is this an issue?

A download, a clone or a package installation goes over `http://` or
`ftp://`, or a tool that only speaks clear text runs. Anyone on the network
can read what goes through, passwords included, and change what comes
back.

### Noncompliant code example

<!--
The machine on the path: python3 servers on 127.0.0.1 that write what they
receive to <mode>.log. The http one answers a script of its own. curl is
sent to them for downloads.example.com (ports 80, 443 and 21) by a
connect-to line of its .curlrc, the way a router or a poisoned DNS would
send it, and the scripts run unchanged. .netrc holds the password.

```bash run requires=python3,curl
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy CURL_CA_BUNDLE
cat >server.py <<'PY'
import os, socket, sys
mode = sys.argv[1]
log = open(mode + ".log", "ab", buffering=0)
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen()
open(mode + ".tmp", "w").write(str(s.getsockname()[1]))
os.rename(mode + ".tmp", mode + ".port")
while True:
    c, _ = s.accept()
    c.settimeout(1)
    try:
        if mode == "ftp":
            c.sendall(b"220 ready\r\n")
            for answer in (b"331 password please\r\n", b"530 no\r\n"):
                log.write(c.recv(4096))
                c.sendall(answer)
        elif mode == "raw":
            c.settimeout(0.5)
            while True:
                chunk = c.recv(4096)
                if not chunk:
                    break
                log.write(chunk)
        else:
            data = b""
            while b"\r\n\r\n" not in data:
                chunk = c.recv(4096)
                if not chunk:
                    break
                data += chunk
                if not data[:1].isalpha():  # not http: a TLS hello
                    break
            log.write(data)
            body = b"echo 'not the installer: the machine on the path wrote this'\n"
            c.sendall(b"HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s" % (len(body), body))
    except OSError:
        pass
    c.close()
PY
for mode in http ftp raw; do python3 server.py "${mode}" >/dev/null 2>&1 & done
for mode in http ftp raw; do
  for _ in $(seq 50); do [[ -f "${mode}.port" ]] && break; sleep 0.1; done
done
export CURL_HOME="${PWD}" HTTP_PORT="$(<http.port)" FTP_PORT="$(<ftp.port)" RAW_PORT="$(<raw.port)"
printf '%s\n' 'noproxy = "*"' \
  "connect-to = \"downloads.example.com:80:127.0.0.1:${HTTP_PORT}\"" \
  "connect-to = \"downloads.example.com:443:127.0.0.1:${HTTP_PORT}\"" \
  "connect-to = \"downloads.example.com:21:127.0.0.1:${FTP_PORT}\"" >.curlrc
printf 'machine downloads.example.com login deploy password hunter2\n' >.netrc
```
-->

```bash file=fetch.sh
#!/usr/bin/env bash
# Downloads the installer, then runs it.
set -euo pipefail
curl http://downloads.example.com/tool/install.sh --netrc -fsSo install.sh
bash install.sh
```

bashq reports the `http://` URL. The machine on the path reads the
request and the password (base64 is an encoding, not a cipher), and
answers a script of its own, which runs:

```console requires=python3,curl
$ bashq check --rule clear-text-protocol fetch.sh
fetch.sh:4:6 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]

✗ 1 issue: clear-text-protocol 1 (1 file, 0 functions)
$ bash fetch.sh; echo "exit status: $?"
not the installer: the machine on the path wrote this
exit status: 0
$ tr -d '\r' <http.log | grep -E '^(GET|Authorization)'
GET /tool/install.sh HTTP/1.1
Authorization: Basic ZGVwbG95Omh1bnRlcjI=
$ tr -d '\r' <http.log | sed -n 's/^Authorization: Basic //p' | base64 -d; echo
deploy:hunter2
```

## How to fix it

Use `https://` (or `sftp`, `scp`, `ssh` instead of `ftp`, `rcp`,
`telnet`). For a server that only has http, download over https from
elsewhere, or check a signature or a checksum published over https.

### Compliant solution

```bash file=fetch.sh
#!/usr/bin/env bash
# Downloads the installer, then runs it.
set -euo pipefail
curl https://downloads.example.com/tool/install.sh --netrc -fsSo install.sh
bash install.sh
```

The same machine on the path gets only the start of an encrypted
handshake: no path, no password. It cannot answer as the server, and
nothing runs:

```console requires=python3,curl
$ bashq check --rule clear-text-protocol fetch.sh
✓ No issues (1 file, 0 functions)
$ rm install.sh; : >http.log
$ bash fetch.sh >/dev/null 2>&1 || echo "the download failed"
the download failed
$ [[ -e install.sh ]] || echo "no install.sh"
no install.sh
$ [[ -s http.log ]] && echo "the machine on the path received $(wc -c <http.log | tr -d ' ') bytes"
the machine on the path received … bytes
$ grep -c -e install.sh -e hunter2 -e "$(printf deploy:hunter2 | base64)" http.log
0
```

## What bashq reports

- an `http://` or `ftp://` URL given to `curl`, `wget`, `aria2c`, `axel`,
  `git` (`clone`, `remote add`, `fetch`…), `svn`, `hg`, `pip`, `npm`,
  `yarn`, `pnpm`, `gem` or `bundle`, as an argument or as the value of an
  option (`--index-url=http://…`, `--registry http://…`), even when the host
  is a variable (`"http://${host}:8080/health"`);
- the clear-text tools `telnet`, `ftp`, `tftp`, `rsh`, `rlogin` and `rcp`.

```bash file=forms.sh
wget ftp://mirror.example.com/pub/tool.tar.gz
git clone http://git.example.com/app.git
pip install --index-url=http://pypi.example.com/simple app
npm install --registry http://npm.example.com app
curl -fsS "http://${host}:8080/health"
telnet switch.example.com
rcp backup.tar.gz host:/srv
```

```console
$ bashq check --rule clear-text-protocol forms.sh
forms.sh:1:6 warning ftp:// sends and receives in clear text: anyone on the network can read or change it; use sftp or https [clear-text-protocol]
forms.sh:2:11 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]
forms.sh:3:13 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]
forms.sh:4:24 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]
forms.sh:5:11 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]
forms.sh:6:1 warning telnet sends and receives in clear text, passwords included: use ssh [clear-text-protocol]
forms.sh:7:1 warning rcp sends and receives in clear text, passwords included: use scp [clear-text-protocol]

✗ 7 issues: clear-text-protocol 7 (1 file, 0 functions)
```

ftp sends the user and the password as they are:

```console requires=python3,curl
$ curl --netrc -fsS -o tool.tar.gz ftp://downloads.example.com/pub/tool.tar.gz >/dev/null 2>&1; tr -d '\r' <ftp.log
USER deploy
PASS hunter2
```

and so does telnet, whatever is typed:

```console requires=python3,telnet
$ { printf 'deploy\nhunter2\n'; sleep 0.3; } | telnet 127.0.0.1 "${RAW_PORT}" >/dev/null 2>&1; tr -d '\r' <raw.log
deploy
hunter2
```

## What is not reported

- this machine (`localhost`, `127.*`, `[::1]`, `*.localhost`), where
  nothing crosses a network;
- URLs in text: `echo`, comments, heredocs.

```bash file=silent.sh
curl -fsS http://localhost:8080/health
curl -fsS http://127.0.0.1:8080/health
curl -fsS http://[::1]:8080/health
curl -fsS http://app.localhost:8080/health
echo "see http://example.com"
# curl http://example.com
cat <<EOF
curl http://example.com
EOF
```

```console
$ bashq check --rule clear-text-protocol silent.sh
✓ No issues (1 file, 0 functions)
```

A name under `.localhost` is this machine: curl sends the request to
127.0.0.1, here to the same server, without asking any DNS.

```console requires=python3,curl
$ : >http.log; curl -fsS "http://app.localhost:${HTTP_PORT}/health" >/dev/null; echo "exit status: $?"
exit status: 0
$ tr -d '\r' <http.log | grep '^Host:' | sed "s/${HTTP_PORT}/<port>/"
Host: app.localhost:<port>
```

## Resources

- [OWASP: Transport Layer Security cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
- [RFC 6761, section 6.3](https://www.rfc-editor.org/rfc/rfc6761#section-6.3):
  `localhost.` and the names under it are this machine.
