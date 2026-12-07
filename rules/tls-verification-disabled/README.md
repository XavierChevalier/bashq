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

```bash
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --insecure "$URL" | bash
```

When the server at `$URL` presents a certificate that no authority signed,
as an impostor would, curl refuses it with status 60 (the peer's
certificate cannot be checked), unless told not to check. With
`--insecure`, the script runs whatever that server sent.

```text
install.sh:3:11 error curl --insecure does not check the server's certificate: anyone on the network can pose as the server; fix the certificate or trust its CA [tls-verification-disabled]
```

## How to fix it

Fix the certificate of the server, or trust its CA:
`curl --cacert ca.pem`, `git config http.sslCAInfo ca.pem`,
`NODE_EXTRA_CA_CERTS=ca.pem`, `pip --cert ca.pem`.

### Compliant solution

The script trusts the one CA that signs the server's certificate, here the
server's own certificate, `ca.pem`:

```bash
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --cacert ca.pem "$URL" | bash
```

curl checks the certificate against `ca.pem`, and goes on; any other
certificate is still refused, with status 60.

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

Each line of this script after the shebang is reported, nine errors:

```bash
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

None of this one is:

```bash
#!/usr/bin/env bash
curl -fsSo key.txt "$URL"
curl -fsS -H k "$URL"
echo 'curl -k'
```

Against a server whose certificate nobody trusts, each form turns the
checks off:

- curl: `-k` grouped with other options turns checks off too; the `k` of
  `-o key.txt` does not: curl refuses the certificate, and writes no file.
- wget refuses the certificate, and `--no-check-certificate` takes it.
- git refuses the certificate (OpenSSL builds say "server certificate
  verification failed", GnuTLS builds "SSL certificate verification
  failed"), and `http.sslVerify=false`, in `-c` or in the configuration,
  lets the request through. `GIT_SSL_NO_VERIFY` turns checks off whatever
  its value, even `false`. `http.sslCAInfo` trusts the CA, and checks.
- node: `NODE_TLS_REJECT_UNAUTHORIZED=0` turns checks off (node warns on
  standard error); `NODE_EXTRA_CA_CERTS` trusts the CA. A request made
  with `require("https").get` fails on the self-signed certificate
  without either.
- pip: `--trusted-host` turns checks off for the host; `--cert` trusts the
  CA. Some pip and Python versions fail on `--cert` with an IP address, a
  bug of their own: name the server instead.
- npm: `strict-ssl false`, written to the user's configuration, lets the
  request through.

`PYTHONHTTPSVERIFY=0` changes nothing in python.org's or Ubuntu's Python,
which still fails with `CERTIFICATE_VERIFY_FAILED`; it is reported for the
Pythons that read it. `kubectl`, `helm` and `oc` are not run by the
[proof](proof.test.sh).

## Resources

- [curl: SSL certificate verification](https://curl.se/docs/sslcerts.html)
- [OWASP: Transport Layer Security cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
- [PEP 493: HTTPS verification migration tools for Python 2.7](https://peps.python.org/pep-0493/)
