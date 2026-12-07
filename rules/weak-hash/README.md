[Documentation](../../docs/README.md) › [Rules](../README.md) › `weak-hash`

# weak-hash

| Reports | Default |
| --- | --- |
| md5 or sha1 checks the integrity of a file | on |

## Why is this an issue?

md5 or sha1 checks the integrity of a download. Both are broken: anyone
who can change the file can make another one with the same digest, so the
check passes on a file you did not mean to run.

### Noncompliant code example

<!--
The publisher's files, in published/, and the attacker's tool.bin, in
attacker/: both start with the 128-byte blocks of Wang and Yu's md5
collision (2004), and md5 stays equal whatever suffix both share. The
network is a curl first on the PATH that serves tool.bin from $SERVE and
the rest from published/.

```bash run
mkdir published attacker net
bytes() { printf "$(sed 's/../\\x&/g' <<<"$1")"; printf '\n# tool 1.4\n'; }
bytes d131dd02c5e6eec4693d9a0698aff95c2fcab58712467eab4004583eb8fb7f8955ad340609f4b30283e488832571415a085125e8f7cdc99fd91dbdf280373c5bd8823e3156348f5bae6dacd436c919c6dd53e2b487da03fd02396306d248cda0e99f33420f577ee8ce54b67080a80d1ec69821bcb6a8839396f9652b6ff72a70 >published/tool.bin
bytes d131dd02c5e6eec4693d9a0698aff95c2fcab50712467eab4004583eb8fb7f8955ad340609f4b30283e4888325f1415a085125e8f7cdc99fd91dbd7280373c5bd8823e3156348f5bae6dacd436c919c6dd53e23487da03fd02396306d248cda0e99f33420f577ee8ce54b67080280d1ec69821bcb6a8839396f965ab6ff72a70 >attacker/tool.bin
(cd published && md5sum tool.bin >tool.bin.md5 && sha256sum tool.bin >tool.bin.sha256)
cat >net/curl <<'SH'
#!/usr/bin/env bash
name="${!#}"
name="${name##*/}"
if [[ "${name}" == tool.bin ]]; then cp "${DOC_DIR}/${SERVE}/${name}" .; else cp "${DOC_DIR}/published/${name}" .; fi
SH
chmod +x net/curl
export PATH="${PWD}/net:${PATH}" DOC_DIR="${PWD}"
mkdir run
```
-->

```bash file=run/install.sh
#!/usr/bin/env bash
# Downloads the tool and checks it.
set -euo pipefail

base="https://downloads.example.com/tool"
curl -fsSLO "${base}/tool.bin"
curl -fsSLO "${base}/tool.bin.md5"

md5sum -c tool.bin.md5
```

The publisher's `tool.bin` and the attacker's are two different files with
the same md5 digest (they start with the blocks of Wang and Yu's md5
collision, 2004). bashq reports the check, and bash shows why: served the
attacker's file, the script checks it and finds it OK.

```console
$ bashq check --rule weak-hash run/install.sh
run/install.sh:9:1 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]

✗ 1 issue: weak-hash 1 (1 file, 0 functions)
$ cmp -s published/tool.bin attacker/tool.bin || echo "the files differ"
the files differ
$ md5sum published/tool.bin attacker/tool.bin
fd3e0a7ffabc79d0c9c01fb54ba37aad  published/tool.bin
fd3e0a7ffabc79d0c9c01fb54ba37aad  attacker/tool.bin
$ cd run && SERVE=attacker bash install.sh; echo "exit status: $?"; cd ..
tool.bin: OK
exit status: 0
```

## How to fix it

Check a sha256 digest: `sha256sum -c app.tar.gz.sha256`. Better, check a
signature (`gpg --verify`, `cosign verify-blob`, `minisign -V`): a digest
published next to the file is changed with it.

### Compliant solution

```bash file=run/install.sh
#!/usr/bin/env bash
# Downloads the tool and checks it.
set -euo pipefail

base="https://downloads.example.com/tool"
curl -fsSLO "${base}/tool.bin"
curl -fsSLO "${base}/tool.bin.sha256"

sha256sum -c tool.bin.sha256
```

The attacker's file fails the check, the publisher's passes it:

```console
$ bashq check --rule weak-hash run/install.sh
✓ No issues (1 file, 0 functions)
$ cd run && SERVE=attacker bash install.sh; echo "exit status: $?"; cd ..
tool.bin: FAILED
…
exit status: 1
$ cd run && SERVE=published bash install.sh; echo "exit status: $?"; cd ..
tool.bin: OK
exit status: 0
```

## What bashq reports

`md5sum`, `md5`, `sha1sum`, `sha1`, `shasum` without `-a` or with `-a 1`
(its default is sha1), `openssl md5`, `openssl sha1`, `openssl dgst
-md5`/`-sha1`, when they check digests (`-c`, `--check`) or when the file
downloads something (`curl`, `wget`, `fetch`, `aria2c`, `scp`, `rsync`).

```bash file=forms.sh
sha1sum --check app.sha1
shasum -c app.sha1
shasum -a 1 -c app.sha1
curl -fsSLO https://example.com/app && md5 app
wget https://example.com/app && openssl dgst -sha1 app
curl -fsSLO https://example.com/app && openssl md5 app
```

```console
$ bashq check --rule weak-hash forms.sh
forms.sh:1:1 warning sha1 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
forms.sh:2:1 warning sha1 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
forms.sh:3:1 warning sha1 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
forms.sh:4:40 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
forms.sh:5:33 warning sha1 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
forms.sh:6:40 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]

✗ 6 issues: weak-hash 6 (1 file, 0 functions)
```

`shasum` without `-a` is sha1:

```console requires=shasum
$ shasum published/tool.bin; sha1sum published/tool.bin; shasum -a 1 published/tool.bin
66ec50281062865aec0805ea59bd1505fa081349  published/tool.bin
66ec50281062865aec0805ea59bd1505fa081349  published/tool.bin
66ec50281062865aec0805ea59bd1505fa081349  published/tool.bin
```

No sha1 collision is shown here: the public ones (SHAttered, 2017;
Shambles, 2020) are files too large for a page, and making one takes days
of GPUs.

## What is not reported

- md5 or sha1 used to notice a local change (a configuration file edited
  since the package installed it), in a file that downloads nothing and
  checks no digest list: nobody crafts the input;
- `sha256sum`, `shasum -a 256`, `openssl dgst -sha256`.

```bash file=local.sh
[[ "$(md5sum <app.conf)" == "$(cat app.conf.md5)" ]] || echo "app.conf was edited"
```

```bash file=sha256.sh
curl -fsSLO https://example.com/app
sha256sum -c app.sha256
shasum -a 256 -c app.sha256
openssl dgst -sha256 app
```

```console
$ bashq check --rule weak-hash local.sh sha256.sh
✓ No issues (2 files, 0 functions)
```

The same md5 in a file that downloads something is reported: the file
checked may be the download.

```console
$ cat sha256.sh local.sh >both.sh && bashq check --rule weak-hash both.sh
both.sh:5:7 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]

✗ 1 issue: weak-hash 1 (1 file, 0 functions)
```

## Resources

- [SHAttered](https://shattered.io/): the first sha1 collision.
