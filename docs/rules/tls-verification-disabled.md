[Documentation](../README.md) › [Rules](README.md) › `tls-verification-disabled`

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
self-signed certificate that nobody trusts, made for the run.

```bash run requires=openssl,python3,curl
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy CURL_CA_BUNDLE SSL_CERT_FILE SSL_CERT_DIR
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj /CN=127.0.0.1 \
  -addext subjectAltName=IP:127.0.0.1 -keyout key.pem -out ca.pem 2>/dev/null
cat >server.py <<'PY'
import http.server, os, ssl
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        body = b"echo 'installing what the server sent'\n"
        self.send_response(200)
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

## Resources

- [curl: SSL certificate verification](https://curl.se/docs/sslcerts.html)
- [OWASP: Transport Layer Security cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
