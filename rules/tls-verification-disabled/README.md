[Documentation](../../docs/README.md) › [Rules](../README.md) › `tls-verification-disabled`

# tls-verification-disabled

| Reports | Default |
| --- | --- |
| TLS certificates are not checked: curl -k, wget --no-check-certificate | on, error |

## Why is this an issue?

A command is told not to check the TLS certificate of the server. Anyone on
the network path (a café Wi-Fi, a compromised proxy, a hostile CI runner
neighbour) can then pose as the server and send what they like: a
different binary, a different package, a different answer. The severity is
`error`.

### Noncompliant code example

<!--
A stand-in for the impostor: an https server on 127.0.0.1 with a
self-signed certificate that nobody trusts, made for the run. It serves
/install.sh, answers 404 to anything else, and logs every path it is asked
for to requests.log.

```bash run requires=openssl,python3,curl
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy CURL_CA_BUNDLE SSL_CERT_FILE SSL_CERT_DIR
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=127.0.0.1 \
  -addext subjectAltName=IP:127.0.0.1,DNS:localhost -keyout key.pem -out ca.pem 2>/dev/null
cat >server.py <<'PY'
import http.server, os, ssl
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        with open("requests.log", "a") as f:
            f.write(self.path + "\n")
        ok = self.path == "/install.sh"
        body = b"echo 'installing what the server sent'\n" if ok else b""
        self.send_response(200 if ok else 404)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)
    def log_message(self, *a): pass
s = http.server.HTTPServer(("127.0.0.1", 0), H)
ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
ctx.load_cert_chain("ca.pem", "key.pem")
s.socket = ctx.wrap_socket(s.socket, server_side=True)
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()
PY
python3 server.py >/dev/null 2>&1 &  # a refused handshake prints a traceback
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export URL="https://127.0.0.1:$(<port)/install.sh"
```
-->

```bash file=install.sh
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --insecure "$URL" | bash
```

The server at `$URL` presents a certificate that no authority signed, as an
impostor would. curl refuses it (60: the peer's certificate cannot be
checked), unless told not to check, and the script runs what it sent:

```console requires=openssl,python3,curl
$ bashq check --rule tls-verification-disabled install.sh
install.sh:3:11 error curl --insecure does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]

✗ 1 issue: tls-verification-disabled 1 (1 file, 0 functions)
$ curl -fs "$URL" >/dev/null; echo "exit status: $?"
exit status: 60
$ bash install.sh
installing what the server sent
```

## How to fix it

Fix the certificate of the server, or trust its CA:
`curl --cacert ca.pem`, `git config http.sslCAInfo ca.pem`,
`NODE_EXTRA_CA_CERTS=ca.pem`, `pip --cert ca.pem`.

### Compliant solution

The script trusts the one CA that signs the server's certificate, here the
server's own certificate, `ca.pem`:

```bash file=install.sh
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --cacert ca.pem "$URL" | bash
```

```console requires=openssl,python3,curl
$ bashq check --rule tls-verification-disabled install.sh
✓ No issues (1 file, 0 functions)
$ bash install.sh
installing what the server sent
```

Any other certificate is still refused:

```console requires=openssl,python3,curl
$ openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=other -keyout other-key.pem -out other.pem 2>/dev/null
$ curl -fs --cacert other.pem "$URL" >/dev/null; echo "exit status: $?"
exit status: 60
```

## What bashq reports

| Form | Example |
| --- | --- |
| curl | `curl -k`, grouped (`curl -sSkL`), `curl --insecure` |
| wget | `wget --no-check-certificate` |
| git | `git -c http.sslVerify=false …`, `git config [--global] http.sslVerify false` (also `0`, `no`, `off`) |
| environment | `GIT_SSL_NO_VERIFY` set to anything (git turns checking off whatever the value, even `false`), `NODE_TLS_REJECT_UNAUTHORIZED=0`, `PYTHONHTTPSVERIFY=0` (read by the Pythons that apply PEP 493, such as Red Hat's; python.org's and Ubuntu's ignore it): assigned, exported, as a command prefix or through `env` |
| package managers | `pip install --trusted-host …`, `npm`/`yarn`/`pnpm config set strict-ssl false` |
| Kubernetes | `kubectl`, `helm`, `oc` with `--insecure-skip-tls-verify` (or `=true`) |

Short options are parsed: the `k` in `curl -o key.txt` or `curl -H k` is a
value, not `-k`. Commands are read through `sudo` and `env`. Text (`echo
'curl -k'`, comments) is never a command.

```bash file=forms.sh
#!/usr/bin/env bash
curl -fsSkL "$URL"
wget -q -O- --no-check-certificate "$URL"
git -c http.sslVerify=false ls-remote "${BASE}repo.git"
git config --global http.sslVerify false
GIT_SSL_NO_VERIFY=false git ls-remote "${BASE}repo.git"
NODE_TLS_REJECT_UNAUTHORIZED=0 node get.js "$URL"
export PYTHONHTTPSVERIFY=0
pip install --trusted-host 127.0.0.1 --index-url "${BASE}simple" tool
npm config set strict-ssl false
```

```bash file=short.sh
#!/usr/bin/env bash
curl -fsSo key.txt "$URL"
curl -fsS -H k "$URL"
echo 'curl -k'
```

```console
$ bashq check --rule tls-verification-disabled forms.sh
forms.sh:2:6 error curl --insecure does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:3:13 error wget --no-check-certificate does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:4:8 error git -c http.sslVerify=false does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:5:21 error git config http.sslVerify false does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:6:1 error GIT_SSL_NO_VERIFY does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:7:1 error NODE_TLS_REJECT_UNAUTHORIZED=0 does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:8:8 error PYTHONHTTPSVERIFY=0 does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:9:13 error pip --trusted-host does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
forms.sh:10:16 error npm strict-ssl false does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]

✗ 9 issues: tls-verification-disabled 9 (1 file, 0 functions)
$ bashq check --rule tls-verification-disabled short.sh
✓ No issues (1 file, 0 functions)
```

Each form, run against the server above: first refused, then let through.
`reached` tells whether a request for a path got to the server, past the
TLS handshake, then forgets the requests:

<!--
Only what each command sets: no proxy, no CA bundle, no user or system
configuration of git, pip or npm.

```bash run requires=openssl,python3
unset GIT_SSL_CAINFO GIT_SSL_NO_VERIFY "${!GIT_CONFIG@}" NODE_OPTIONS NODE_EXTRA_CA_CERTS \
  NODE_TLS_REJECT_UNAUTHORIZED PIP_CERT REQUESTS_CA_BUNDLE PYTHONHTTPSVERIFY \
  npm_config_https_proxy npm_config_proxy YARN_HTTPS_PROXY
export NO_PROXY=127.0.0.1,localhost no_proxy=127.0.0.1,localhost
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL="$PWD/gitconfig"
export PIP_CONFIG_FILE=/dev/null PIP_DISABLE_PIP_VERSION_CHECK=1
export NPM_CONFIG_USERCONFIG="$PWD/npmrc" npm_config_update_notifier=false
export BASE="${URL%install.sh}"
```
-->

```console requires=openssl,python3
$ reached() { if grep -qs "$1" requests.log; then echo "reached the server"; else echo "refused"; fi; : >requests.log; }
$ : >requests.log
```

curl: `-k` grouped with other options turns checks off too; the `k` of
`-o key.txt` does not, and curl writes no file:

```console requires=openssl,python3,curl
$ curl -fsSkL "$URL"
echo 'installing what the server sent'
$ curl -fsSo key.txt "$URL" 2>/dev/null; echo "exit status: $?"; ls key.txt 2>/dev/null || echo "no key.txt"
exit status: 60
no key.txt
```

wget:

```console requires=openssl,python3,wget
$ wget -q -O- "$URL" || echo "wget refuses it"
wget refuses it
$ wget -q -O- --no-check-certificate "$URL"
echo 'installing what the server sent'
```

git refuses the certificate (OpenSSL builds say "server certificate
verification failed", GnuTLS builds "SSL certificate verification
failed"), and `http.sslVerify=false`, in `-c` or in the configuration, lets
it through. `GIT_SSL_NO_VERIFY` turns checks off whatever its value, even
`false`. `http.sslCAInfo` trusts the CA, and checks:

```console requires=openssl,python3,git
$ git ls-remote "${BASE}repo.git" 2>&1 | grep -o 'certificate verification failed'; reached repo.git
certificate verification failed
refused
$ git -c http.sslVerify=false ls-remote "${BASE}repo.git" >/dev/null 2>&1; reached repo.git
reached the server
$ git config --global http.sslVerify false
$ git ls-remote "${BASE}repo.git" >/dev/null 2>&1; reached repo.git
reached the server
$ git config --global --unset http.sslVerify
$ GIT_SSL_NO_VERIFY=false git ls-remote "${BASE}repo.git" >/dev/null 2>&1; reached repo.git
reached the server
$ git config --global http.sslCAInfo "$PWD/ca.pem"
$ git ls-remote "${BASE}repo.git" 2>&1 | grep -c certificate; reached repo.git
0
reached the server
$ git config --global --unset http.sslCAInfo
```

node: `NODE_TLS_REJECT_UNAUTHORIZED=0` turns checks off (node warns on
standard error), `NODE_EXTRA_CA_CERTS` trusts the CA:

```bash file=get.js
require("https").get(process.argv[2], r => r.pipe(process.stdout))
  .on("error", e => { console.error(e.code); process.exit(1) })
```

```console requires=openssl,python3,node
$ node get.js "$URL"; echo "exit status: $?"
DEPTH_ZERO_SELF_SIGNED_CERT
exit status: 1
$ NODE_TLS_REJECT_UNAUTHORIZED=0 node get.js "$URL" 2>/dev/null
echo 'installing what the server sent'
$ NODE_EXTRA_CA_CERTS=ca.pem node get.js "$URL"
echo 'installing what the server sent'
```

pip: `--trusted-host` turns checks off for the host; `--cert` trusts the
CA. The `--cert` run names the server `localhost`: some pip and Python
versions fail on `--cert` with an IP address, a bug of their own.

```console requires=openssl,python3,pip3
$ pip3 download -q --retries 0 --timeout 5 --no-deps -d dl --index-url "${BASE}simple" nothing-here >/dev/null 2>&1; reached /simple/
refused
$ pip3 download -q --retries 0 --timeout 5 --no-deps -d dl --trusted-host 127.0.0.1 --index-url "${BASE}simple" nothing-here >/dev/null 2>&1; reached /simple/nothing-here
reached the server
$ pip3 download -q --retries 0 --timeout 5 --no-deps -d dl --cert ca.pem --index-url "${BASE/127.0.0.1/localhost}simple" nothing-here >/dev/null 2>&1; reached /simple/nothing-here
reached the server
```

npm: `strict-ssl false`, written to the user's configuration, lets the
request through:

```console requires=openssl,python3,npm
$ npm view --registry "$BASE" --fetch-retries 0 nothing-here >/dev/null 2>&1; reached nothing-here
refused
$ npm config set strict-ssl false && grep strict-ssl npmrc
strict-ssl=false
$ npm view --registry "$BASE" --fetch-retries 0 nothing-here >/dev/null 2>&1; reached nothing-here
reached the server
```

`PYTHONHTTPSVERIFY=0` changes nothing in the Python that runs this page;
it is reported for the Pythons that read it:

```console requires=openssl,python3
$ PYTHONHTTPSVERIFY=0 python3 -c 'import sys, urllib.request; urllib.request.urlopen(sys.argv[1])' "$URL" 2>err.txt; echo "exit status: $?"; grep -o CERTIFICATE_VERIFY_FAILED err.txt | sort -u
exit status: 1
CERTIFICATE_VERIFY_FAILED
```

`kubectl`, `helm` and `oc` are not run here.

## Resources

- [curl: SSL certificate verification](https://curl.se/docs/sslcerts.html)
- [OWASP: Transport Layer Security cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
- [PEP 493: HTTPS verification migration tools for Python 2.7](https://peps.python.org/pep-0493/)
