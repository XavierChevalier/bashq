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

```bash
#!/usr/bin/env bash
# Downloads the installer, then runs it.
set -euo pipefail
curl http://downloads.example.com/tool/install.sh --netrc -fsSo install.sh
bash install.sh
```

bashq reports the `http://` URL. A machine on the path (a router, a
poisoned DNS) reads the request and the password: curl sends `--netrc`
credentials in an `Authorization: Basic` header, and base64 is an
encoding, not a cipher. It can also answer a script of its own, and
`bash install.sh` runs it.

```text
fetch.sh:4:6 warning http:// sends and receives in clear text: anyone on the network can read or change it; use https [clear-text-protocol]
```

## How to fix it

Use `https://` (or `sftp`, `scp`, `ssh` instead of `ftp`, `rcp`,
`telnet`). For a server that only has http, download over https from
elsewhere, or check a signature or a checksum published over https.

### Compliant solution

```bash
#!/usr/bin/env bash
# Downloads the installer, then runs it.
set -euo pipefail
curl https://downloads.example.com/tool/install.sh --netrc -fsSo install.sh
bash install.sh
```

The same machine on the path gets only the start of an encrypted
handshake: no path, no password. It cannot answer as the server: the
download fails, no `install.sh` is written, and nothing runs.

## What bashq reports

- an `http://` or `ftp://` URL given to `curl`, `wget`, `aria2c`, `axel`,
  `git` (`clone`, `remote add`, `fetch`…), `svn`, `hg`, `pip`, `npm`,
  `yarn`, `pnpm`, `gem` or `bundle`, as an argument or as the value of an
  option (`--index-url=http://…`, `--registry http://…`), even when the host
  is a variable (`"http://${host}:8080/health"`);
- the clear-text tools `telnet`, `ftp`, `tftp`, `rsh`, `rlogin` and `rcp`.

```bash
wget ftp://mirror.example.com/pub/tool.tar.gz
git clone http://git.example.com/app.git
pip install --index-url=http://pypi.example.com/simple app
npm install --registry http://npm.example.com app
curl -fsS "http://${host}:8080/health"
telnet switch.example.com
rcp backup.tar.gz host:/srv
```

ftp sends the user and the password as they are (`USER deploy`,
`PASS hunter2`), and so does telnet, whatever is typed.

## What is not reported

- this machine (`localhost`, `127.*`, `[::1]`, `*.localhost`), where
  nothing crosses a network;
- URLs in text: `echo`, comments, heredocs.

```bash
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

A name under `.localhost` is this machine: curl sends the request to
127.0.0.1 without asking any DNS.

## Resources

- [OWASP: Transport Layer Security cheat sheet](https://cheatsheetseries.owasp.org/cheatsheets/Transport_Layer_Security_Cheat_Sheet.html)
- [RFC 6761, section 6.3](https://www.rfc-editor.org/rfc/rfc6761#section-6.3):
  `localhost.` and the names under it are this machine.
