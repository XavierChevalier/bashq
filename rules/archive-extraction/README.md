[Documentation](../../docs/README.md) › [Rules](../README.md) › `archive-extraction`

# archive-extraction

| Reports | Default |
| --- | --- |
| an archive is extracted with absolute paths or unchecked | on |

## Why is this an issue?

An archive is extracted without care:

- an archive downloaded, then extracted with no check of a checksum or
  signature in between: a compromised mirror unpacks whatever it sent, and
  a cut download unpacks what arrived;
- a download piped straight into tar, `curl … | tar xz`: the same, with no
  file to check at all;
- `tar -P` (`--absolute-names`) extracts absolute paths and `..` as they
  are: the archive can write anywhere the script can, `/etc` included.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1.
curl -fsSLo app.tgz "$1/app.tgz"
tar -xzf app.tgz
```

When the mirror serves an archive with a payload the genuine one does not
hold, the script unpacks it, payload included, and succeeds.

A download cut short is unpacked up to the cut: the script fails, after
tar has written the first file and part of the second.

## How to fix it

Download to a file, check its checksum or signature, then extract it,
under `set -e`, which stops the script when the check fails. Drop `-P`.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1, checked against $2.
expected_sha256="$2"
curl -fsSLo app.tgz "$1/app.tgz"
echo "${expected_sha256}  app.tgz" | sha256sum -c -
tar -xzf app.tgz
```

When the mirror serves the archive with the payload, `sha256sum -c` prints
`app.tgz: FAILED`, and the script stops before tar, with only `app.tgz`
downloaded. The genuine archive passes the check (`app.tgz: OK`), and is
extracted.

Without `set -e`, the check stops nothing: `sha256sum -c` prints `FAILED`
and tar extracts the archive all the same, and the script exits 0.

## What bashq reports

- An archive downloaded (`curl -o`, `curl -O`, `wget -O`, `wget URL`),
  then extracted (`tar x`, `unzip`) with no check in between, in source
  order. The download and the extraction are matched by the file name, as
  the script writes it. Any checksum or signature command between them
  counts as the check: `sha256sum` (and the other `sha*sum`, `shasum`,
  `b2sum`), `gpg --verify`, `gpgv`, `cosign`, `minisign`,
  `openssl … -verify`.
- A download piped into tar.
- `tar -P` when extracting.

```bash
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1.
curl -fsSL "$1/app.tgz" | tar -xz
tar -xPf backup.tar
```

```text
install.sh:4:1 warning a download is extracted as it arrives, unchecked: download it to a file, verify its checksum or signature (sha256sum -c), then extract it [archive-extraction]
install.sh:5:1 warning tar -P extracts absolute paths and .. as they are: the archive can write anywhere; drop -P [archive-extraction]
```

The piped download unpacks what the mirror sent, payload included.

Take an archive with a member with an absolute path and one with a `..`
path. Without `-P`, tar strips the leading `/`, refuses the `..` member
(`Member name contains '..'`, exit status 2), and writes only under the
current directory; with `-P`, it writes both where they point.

## What is not reported

- `tar -P` when creating an archive: it reads absolute paths, and writes
  nothing outside;
- a download sent to standard output and redirected to a file
  (`wget -qO- … > a.tgz`), and extractions in another file: they are not
  followed.

```bash
tar -cPf app.tar /etc/app
wget -qO- "$1/app.tgz" >a.tgz
tar -xzf a.tgz
```

## Resources

- [GNU tar manual: Absolute File Names](https://www.gnu.org/software/tar/manual/html_node/absolute.html)
- [GNU coreutils: `sha2` utilities (`sha256sum -c`)](https://www.gnu.org/software/coreutils/manual/html_node/sha2-utilities.html)
