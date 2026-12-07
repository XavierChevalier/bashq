[Documentation](../README.md) › [Rules](README.md) › `archive-extraction`

# archive-extraction

| Reports | Default |
| --- | --- |
| an archive is extracted with absolute paths or unchecked | on |

An archive is extracted without care:

- `tar -P` (`--absolute-names`) extracts absolute paths and `..` as they
  are: the archive can write anywhere the script can, `/etc` included;
- an archive downloaded (`curl -o`, `curl -O`, `wget -O`, `wget URL`), then
  extracted (`tar x`, `unzip`) with no check of a checksum or signature in
  between, in source order: a compromised mirror or a cut download unpacks
  whatever it sent;
- a download piped straight into tar: `curl … | tar xz`.

```text
install.sh:12:1 warning app.tgz is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c) [archive-extraction]
```

The download and the extraction are matched by the file name, as the script
writes it. Any checksum or signature command between them counts as the
check: `sha256sum` (and the other `sha*sum`, `shasum`, `b2sum`), `gpg
--verify`, `gpgv`, `cosign`, `minisign`, `openssl … -verify`. Not followed:
a download sent to standard output and redirected to a file
(`wget -qO- … > a.tgz`), and extractions in another file. `tar -P` when
creating an archive is not reported.

**Fix it.** Under `set -e`, which stops the script when the check fails
(without it, `sha256sum -c` prints `FAILED` and tar extracts the archive
all the same):

```bash
set -euo pipefail
curl -fsSLo app.tgz "https://example.com/app-${version}.tgz"
echo "${expected_sha256}  app.tgz" | sha256sum -c -
tar -xzf app.tgz
```
