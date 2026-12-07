[Documentation](../README.md) › [Rules](README.md) › `weak-hash`

# weak-hash

| Reports | Default |
| --- | --- |
| md5 or sha1 checks the integrity of a file | on |

md5 or sha1 checks the integrity of a download. Both are broken: anyone
who can change the file can make another one with the same digest, so the
check passes on a file you did not mean to run.

```text
install.sh:9:1 warning md5 is broken: two files can have the same digest; use sha256sum, or check a signature [weak-hash]
```

Reported: `md5sum`, `md5`, `sha1sum`, `sha1`, `shasum` without `-a` or
with `-a 1` (its default is sha1), `openssl md5`, `openssl sha1`,
`openssl dgst -md5`/`-sha1`, when they check digests (`-c`, `--check`) or
when the file downloads something (`curl`, `wget`, `fetch`, `aria2c`,
`scp`, `rsync`).

Not reported: md5 or sha1 used to notice a local change (a configuration
file edited since the package installed it), where nobody crafts the
input; `sha256sum`, `shasum -a 256`, `openssl dgst -sha256`.

**Fix it.** `sha256sum -c app.tar.gz.sha256`, or better, check a signature
(`gpg --verify`, `cosign verify-blob`, `minisign -V`).
