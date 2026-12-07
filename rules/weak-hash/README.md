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

```bash
#!/usr/bin/env bash
# Downloads the tool and checks it.
set -euo pipefail

base="https://downloads.example.com/tool"
curl -fsSLO "${base}/tool.bin"
curl -fsSLO "${base}/tool.bin.md5"

md5sum -c tool.bin.md5
```

bashq reports the check. Two different files can have the same md5
digest: a `tool.bin` that starts with the blocks of Wang and Yu's md5
collision (2004), and the attacker's, which starts with the other half of
the collision, share the digest `fd3e0a7ffabc79d0c9c01fb54ba37aad`. Served
the attacker's file, the script checks it, prints `tool.bin: OK`, and
exits with status 0.

```text
install.sh:9:1 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
```

## How to fix it

Check a sha256 digest: `sha256sum -c app.tar.gz.sha256`. Better, check a
signature (`gpg --verify`, `cosign verify-blob`, `minisign -V`): a digest
published next to the file is changed with it.

### Compliant solution

```bash
#!/usr/bin/env bash
# Downloads the tool and checks it.
set -euo pipefail

base="https://downloads.example.com/tool"
curl -fsSLO "${base}/tool.bin"
curl -fsSLO "${base}/tool.bin.sha256"

sha256sum -c tool.bin.sha256
```

The attacker's file fails the check (`tool.bin: FAILED`, status 1); the
publisher's passes it.

## What bashq reports

`md5sum`, `md5`, `sha1sum`, `sha1`, `shasum` without `-a` or with `-a 1`
(its default is sha1), `openssl md5`, `openssl sha1`, `openssl dgst
-md5`/`-sha1`, when they check digests (`-c`, `--check`) or when the file
downloads something (`curl`, `wget`, `fetch`, `aria2c`, `scp`, `rsync`).

```bash
sha1sum --check app.sha1
shasum -c app.sha1
shasum -a 1 -c app.sha1
curl -fsSLO https://example.com/app && md5 app
wget https://example.com/app && openssl dgst -sha1 app
curl -fsSLO https://example.com/app && openssl md5 app
```

`shasum` without `-a` is sha1: it prints the same digest as `sha1sum` and
`shasum -a 1`. No sha1 collision is shown here: the public ones
(SHAttered, 2017; Shambles, 2020) are large files, and making one takes
days of GPUs.

## What is not reported

- md5 or sha1 used to notice a local change (a configuration file edited
  since the package installed it), in a file that downloads nothing and
  checks no digest list: nobody crafts the input;
- `sha256sum`, `shasum -a 256`, `openssl dgst -sha256`.

```bash
# local.sh
[[ "$(md5sum <app.conf)" == "$(cat app.conf.md5)" ]] || echo "app.conf was edited"
```

```bash
# sha256.sh
curl -fsSLO https://example.com/app
sha256sum -c app.sha256
shasum -a 256 -c app.sha256
openssl dgst -sha256 app
```

The same md5 in a file that downloads something is reported: the file
checked may be the download. Both files joined into one:

```text
both.sh:5:7 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
```

## Resources

- [SHAttered](https://shattered.io/): the first sha1 collision.
