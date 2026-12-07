[Documentation](../../docs/README.md) › [Rules](../README.md) › `download-without-checksum`

# download-without-checksum

| Reports | Default |
| --- | --- |
| a downloaded file is run or installed without a checksum or signature check | on |

## Why is this an issue?

A file is downloaded with `curl` or `wget`, then run or installed, with no
checksum or signature check in between. HTTPS proves which server sent the
bytes, not that they are the ones you expect: a compromised server, mirror
or release runs its code on the machine, with the script's rights, often
root. [`remote-code`](../remote-code/README.md) reports the download piped straight
into a shell; this rule reports the two-step form, just as unsafe when
nothing checks the file.

### Noncompliant code example

<!--
A stand-in for the compromised server: plain http on 127.0.0.1 (the claim
is about what the bytes are, which TLS does not vouch for), serving the
directory www, whose install script has been tampered with: it leaves a
file named pwned.

```bash run requires=curl,python3
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
mkdir -p www
printf '%s\n' 'touch pwned' 'echo "installed"' >www/install-1.2.0.sh
cat >server.py <<'PY'
import functools, http.server, os
h = functools.partial(http.server.SimpleHTTPRequestHandler, directory="www")
h.func.log_message = lambda *a: None
s = http.server.HTTPServer(("127.0.0.1", 0), h)
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()
PY
python3 server.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export BASE_URL="http://127.0.0.1:$(<port)"
```
-->

```bash file=get.sh
#!/usr/bin/env bash
version=1.2.0
curl -fsSLo install.sh "${BASE_URL:-https://example.com}/install-${version}.sh"
bash install.sh
```

The server at `$BASE_URL` sends a tampered `install.sh`; the script runs
it, and it leaves its file:

```console requires=curl,python3
$ bashq check --rule download-without-checksum get.sh
get.sh:4:1 warning install.sh is downloaded at line 3 and run without a checksum or signature check: a tampered download runs with the script's rights; check it first, sha256sum -c [download-without-checksum]

✗ 1 issue: download-without-checksum 1 (1 file, 0 functions)
$ bash get.sh; echo "exit status: $?"; ls pwned
installed
exit status: 0
pwned
$ rm pwned
```

## How to fix it

Pin the version, and check the file against a digest written in the
script, or check its signature. Stop when the check fails: without
`set -e` or `|| exit 1`, the script prints that the digest did not match,
and runs the file anyway.

A checksum file downloaded from the same server proves less: whoever can
change the file can change it too. Check the signature of that file, or
write the digest in the script.

### Compliant solution

```bash file=get.sh
#!/usr/bin/env bash
version=1.2.0
install_sha256=0f4b4d1bbd4cc4ab7ac0c80e6e1f5fd8e5d29b1aa8e8f0c8d4cd8e1b2e1a3c11
curl -fsSLo install.sh "${BASE_URL:-https://example.com}/install-${version}.sh"
echo "${install_sha256}  install.sh" | sha256sum -c - || exit 1
bash install.sh
```

The digest is that of the expected file: the tampered one fails the check,
and the script stops before it runs. The `|| exit 1` stops it even without
`set -e`.

```console requires=curl,python3
$ bashq check --rule download-without-checksum get.sh
✓ No issues (1 file, 0 functions)
$ bash get.sh 2>/dev/null; echo "exit status: $?"; ls pwned 2>/dev/null || echo "no pwned"
install.sh: FAILED
exit status: 1
no pwned
```

With the digest of the file the server sends, it runs:

```console requires=curl,python3
$ printf '%s\n' 'echo "installed"' >www/install-1.2.0.sh
$ sed "s/^install_sha256=.*/install_sha256=$(sha256sum <www/install-1.2.0.sh | cut -d' ' -f1)/" get.sh >good.sh
$ bash good.sh; echo "exit status: $?"
install.sh: OK
installed
exit status: 0
$ printf '%s\n' 'touch pwned' 'echo "installed"' >www/install-1.2.0.sh
```

Without the `|| exit 1`, the check prints its failure, and the script runs
the file all the same:

```console requires=curl,python3
$ sed 's/ || exit 1$//' get.sh >no-exit.sh
$ bash no-exit.sh 2>/dev/null; echo "exit status: $?"; ls pwned
install.sh: FAILED
installed
exit status: 0
pwned
$ rm pwned
```

A checksum file from the same server vouches for the tampered file:

```bash file=sums.sh
#!/usr/bin/env bash
set -e
curl -fsSLO "${BASE_URL}/install-1.2.0.sh"
curl -fsSLO "${BASE_URL}/SHA256SUMS"
sha256sum -c SHA256SUMS
bash install-1.2.0.sh
```

```console requires=curl,python3
$ (cd www && sha256sum install-1.2.0.sh >SHA256SUMS)
$ bash sums.sh; echo "exit status: $?"; ls pwned
install-1.2.0.sh: OK
installed
exit status: 0
pwned
$ rm pwned
```

## What bashq reports

| Step | Read as |
| --- | --- |
| download | `curl -o FILE`, `--output FILE`, `-O` (the end of the URL), with `--output-dir DIR`; `curl … > FILE`; `wget -O FILE`, `--output-document`, `wget -qO- … > FILE`, or by default the end of the URL, in `-P DIR` |
| run | `bash FILE` and the other shells, past their options (`bash -euo pipefail FILE`, `sh -s < FILE`); `source FILE`, `. FILE`; the file as the command (`./FILE`, `"$tmp/tool"`); `python3`, `perl`, `ruby`, `node` or `php FILE` |
| install | `dpkg -i`, `gdebi`, `apt-get install ./FILE`, `rpm -i`/`-U`/`-F`, `yum` or `dnf install`, `pip install FILE`; `install`, `mv` or `cp` into a bin directory (`/usr/local/bin`, `~/.local/bin`, `$PREFIX/bin`, `$BIN_DIR`), and `install -m 755` anywhere; `chmod +x` of a file downloaded into a bin directory |

Commands run through `sudo`, `env`, `exec` or `timeout` count too. The
download and the use are matched by the path as the script writes it,
quotes aside: `"$tmp/install.sh"`, `$tmp/install.sh` and
`"${tmp}"/install.sh` are the same file. One finding per download, on the
command that runs or installs it.

Any of these between the download and the use, in source order, counts as
the check, whatever file it checks:

- a digest: `sha256sum` and the other `sha*sum`, `shasum`, `b2sum`,
  `md5sum`, `cksum`, `openssl dgst` (bashq does not judge how the digest is
  compared; [`weak-hash`](../weak-hash/README.md) reports md5 and sha1);
- a signature: `gpg --verify`, `gpgv`, `cosign`, `minisign`, `signify`,
  `rpm -K`, `slsa-verifier`, `gh attestation verify`;
- a function of the file that runs one of them, a command the file does
  not define that is named like a check (`verify_download`,
  `lib::checksum`), or a command given one (`retry sha256sum -c sums`).

So bashq is silent on the two weak checks above, the check without
`|| exit 1` and the checksum file from the same server:

```console requires=curl,python3
$ bashq check --rule download-without-checksum no-exit.sh sums.sh
✓ No issues (2 files, 0 functions)
```

## What is not reported

- files only read (`jq . data.json`, `grep`, `cat`), and files never run
  or installed;
- archives extracted, which [`archive-extraction`](../archive-extraction/README.md)
  reports;
- a download and a use in different functions, where the order depends on
  the calls; in two branches of an `if` or a `case` that never both run; or
  when a variable of the path is assigned in between;
- a name looked up in the `PATH` (`tool --version` after
  `curl -O …/tool`), `bash -n FILE`, `bash -c '…' FILE`, and
  `apt-get install name`, which installs a package of the repository;
- downloads from this machine (`file://`, `localhost`), to a path that
  `shift` changes (`"$1"`), or to a name the server picks (`curl -J`,
  `wget --content-disposition`, `wget -r`).

`bash -n FILE` and `bash -c '…' FILE` run nothing of the file:

```console
$ printf '%s\n' 'touch pwned' >check.sh
$ bash -n check.sh; echo "exit status: $?"
exit status: 0
$ bash -c 'echo "checking $0"' check.sh
checking check.sh
$ ls pwned 2>/dev/null || echo "no pwned"
no pwned
```

## Resources

- [GNU coreutils: `sha2` utilities, `--check`](https://www.gnu.org/software/coreutils/manual/html_node/sha2-utilities.html)
