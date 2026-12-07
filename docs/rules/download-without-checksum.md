[Documentation](../README.md) › [Rules](README.md) › `download-without-checksum`

# download-without-checksum

| Reports | Default |
| --- | --- |
| a downloaded file is run or installed without a checksum or signature check | on |

A file is downloaded with `curl` or `wget`, then run or installed, with no
checksum or signature check in between. HTTPS proves which server sent the
bytes, not that they are the ones you expect: a compromised server, mirror
or release runs its code on the machine, with the script's rights, often
root. [`remote-code`](remote-code.md) reports the download piped straight
into a shell; this rule reports the two-step form, just as unsafe when
nothing checks the file.

```text
install.sh:5:1 warning install.sh is downloaded at line 3 and run without a checksum or signature check: a tampered download runs with the script's rights; check it first, sha256sum -c [download-without-checksum]
```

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
  compared; [`weak-hash`](weak-hash.md) reports md5 and sha1);
- a signature: `gpg --verify`, `gpgv`, `cosign`, `minisign`, `signify`,
  `rpm -K`, `slsa-verifier`, `gh attestation verify`;
- a function of the file that runs one of them, a command the file does
  not define that is named like a check (`verify_download`,
  `lib::checksum`), or a command given one (`retry sha256sum -c sums`).

Not reported:

- files only read (`jq . data.json`, `grep`, `cat`), and files never run
  or installed;
- archives extracted, which [`archive-extraction`](archive-extraction.md)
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

**Fix it.** Pin the version, and check the file against a digest written
in the script, or check its signature. Stop when the check fails: without
`set -e` or `|| exit 1`, the script prints that the digest did not match,
and runs the file anyway.

```bash
curl -fsSLo install.sh "https://example.com/install-${version}.sh"
echo "${install_sha256}  install.sh" | sha256sum -c - || exit 1
bash install.sh
```

The `|| exit 1` stops the script on a wrong checksum even without
`set -e`.

A checksum file downloaded from the same server proves less: whoever can
change the file can change it too. Check the signature of that file, or
write the digest in the script.
