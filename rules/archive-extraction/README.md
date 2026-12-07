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

<!--
The mirror: a python3 http.server on 127.0.0.1 that serves mirror/. Its
app.tgz is the genuine archive with a payload added.

```bash run requires=python3,curl
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
mkdir -p genuine/app mirror
echo "the app" >genuine/app/README
tar -czf genuine.tgz -C genuine app
export GENUINE_SHA256="$(sha256sum genuine.tgz | cut -d' ' -f1)"
echo "echo pwned" >genuine/app/payload
tar -czf bad.tgz -C genuine app
rm genuine/app/payload
cp bad.tgz mirror/app.tgz
cat >mirror.py <<'PY'
import functools, http.server, os, sys
class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass
server = http.server.HTTPServer(("127.0.0.1", 0), functools.partial(Quiet, directory="mirror"))
open("port.tmp", "w").write(str(server.server_address[1]))
os.rename("port.tmp", "port")
server.serve_forever()
PY
python3 mirror.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export MIRROR="http://127.0.0.1:$(<port)"
```
-->

```bash file=install.sh
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1.
curl -fsSLo app.tgz "$1/app.tgz"
tar -xzf app.tgz
```

The mirror at `$MIRROR` serves an archive with a payload the genuine one
does not hold; the script unpacks it:

```console requires=python3,curl
$ bashq check --rule archive-extraction install.sh
install.sh:5:1 warning app.tgz is extracted right after its download, unchecked: verify its checksum or signature first (sha256sum -c) [archive-extraction]

✗ 1 issue: archive-extraction 1 (1 file, 0 functions)
$ mkdir dest1 && cd dest1 && bash ../install.sh "$MIRROR"; echo "exit status: $?"
exit status: 0
$ cat app/payload; cd ..
echo pwned
```

A download cut short is unpacked up to the cut: the script fails, after
tar has written the first file and part of the second.

```console requires=python3,curl
$ mkdir -p cut/app && echo "first" >cut/app/1-first && head -c 300000 /dev/urandom >cut/app/2-big
$ tar -czf full.tgz -C cut app/1-first app/2-big && head -c 150000 full.tgz >mirror/app.tgz
$ mkdir dest2 && cd dest2 && bash ../install.sh "$MIRROR" 2>/dev/null; echo "exit status: $?"
exit status: 2
$ cat app/1-first; (( $(stat -c %s app/2-big) < 300000 )) && echo "app/2-big is cut short"; cd ..
first
app/2-big is cut short
```

## How to fix it

Download to a file, check its checksum or signature, then extract it,
under `set -e`, which stops the script when the check fails. Drop `-P`.

### Compliant solution

```bash file=install.sh
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1, checked against $2.
expected_sha256="$2"
curl -fsSLo app.tgz "$1/app.tgz"
echo "${expected_sha256}  app.tgz" | sha256sum -c -
tar -xzf app.tgz
```

The mirror serves the archive with the payload again: the check fails,
and the script stops before tar.

```console requires=python3,curl
$ bashq check --rule archive-extraction install.sh
✓ No issues (1 file, 0 functions)
$ cp bad.tgz mirror/app.tgz
$ mkdir dest3 && cd dest3 && bash ../install.sh "$MIRROR" "$GENUINE_SHA256" 2>/dev/null; echo "exit status: $?"
app.tgz: FAILED
exit status: 1
$ ls; cd ..
app.tgz
```

The genuine archive passes the check, and is extracted:

```console requires=python3,curl
$ cp genuine.tgz mirror/app.tgz
$ mkdir dest4 && cd dest4 && bash ../install.sh "$MIRROR" "$GENUINE_SHA256"; echo "exit status: $?"
app.tgz: OK
exit status: 0
$ ls app; cd ..
README
```

Without `set -e`, the check stops nothing: `sha256sum -c` prints `FAILED`
and tar extracts the archive all the same.

```console requires=python3,curl
$ cp bad.tgz mirror/app.tgz
$ sed -i '/^set -euo pipefail$/d' install.sh
$ mkdir dest5 && cd dest5 && bash ../install.sh "$MIRROR" "$GENUINE_SHA256" 2>/dev/null; echo "exit status: $?"
app.tgz: FAILED
exit status: 0
$ cat app/payload; cd ..
echo pwned
```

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

```bash file=install.sh
#!/usr/bin/env bash
set -euo pipefail
# Installs the app from the mirror given as $1.
curl -fsSL "$1/app.tgz" | tar -xz
tar -xPf backup.tar
```

```console
$ bashq check --rule archive-extraction install.sh
install.sh:4:1 warning a download is extracted as it arrives, unchecked: download it to a file, verify its checksum or signature (sha256sum -c), then extract it [archive-extraction]
install.sh:5:1 warning tar -P extracts absolute paths and .. as they are: the archive can write anywhere; drop -P [archive-extraction]

✗ 2 issues: archive-extraction 2 (1 file, 0 functions)
```

The piped download unpacks what the mirror sent:

```console requires=python3,curl
$ mkdir dest6 && cd dest6 && sed -i '/^tar -xPf/d' ../install.sh && bash ../install.sh "$MIRROR"; echo "exit status: $?"
exit status: 0
$ cat app/payload; cd ..
echo pwned
```

`app.tar` holds a member with an absolute path, into `outside/`, and one
with a `..` path. Without `-P`, tar strips the leading `/`, refuses the
`..` member, and writes only under the directory; with `-P`, it writes
both where they point:

<!--
```bash run
mkdir -p src outside
echo payload >src/evil
tar -C src -cPf app.tar --transform="s|^evil\$|$PWD/outside/abs|" evil
tar -C src -rPf app.tar --transform='s|^evil$|../escaped|' evil
```
-->

```console
$ mkdir x && cd x && tar -xf ../app.tar; echo "exit status: $?"
tar: Removing leading `/' from member names
tar: Removing leading `../' from member names
tar: ../escaped: Member name contains '..'
tar: Exiting with failure status due to previous errors
exit status: 2
$ [[ -e ../outside/abs || -e ../escaped ]] || echo "nothing outside"; find . -type f
nothing outside
./…/outside/abs
$ tar -xPf ../app.tar; echo "exit status: $?"
exit status: 0
$ cat ../outside/abs ../escaped; cd ..
payload
payload
```

## What is not reported

- `tar -P` when creating an archive: it reads absolute paths, and writes
  nothing outside;
- a download sent to standard output and redirected to a file
  (`wget -qO- … > a.tgz`), and extractions in another file: they are not
  followed.

```bash file=create.sh
tar -cPf app.tar /etc/app
wget -qO- "$1/app.tgz" >a.tgz
tar -xzf a.tgz
```

```console
$ bashq check --rule archive-extraction create.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [GNU tar manual: Absolute File Names](https://www.gnu.org/software/tar/manual/html_node/absolute.html)
- [GNU coreutils: `sha2` utilities (`sha256sum -c`)](https://www.gnu.org/software/coreutils/manual/html_node/sha2-utilities.html)
