[Documentation](../../docs/README.md) › [Rules](../README.md) › `hardcoded-uri`

# hardcoded-uri

| Reports | Default |
| --- | --- |
| the same URL written twice in a file: make it a constant | on, note |

## Why is this an issue?

The same URL is written several times in a file. When it changes (a new
API version, a new host), every copy has to be found, and a copy that is
missed keeps the old one: the script then talks to two services. The rule
enforces a convention, it makes no claim about bash; its severity is
`note`.

### Noncompliant code example

```bash file=release.sh
#!/usr/bin/env bash
set -euo pipefail
# Publishes a release: creates it, then uploads its archive.
curl -fsS -X POST "https://api.example.com/v1/${REPO}/releases" -d "{\"tag\": \"$1\"}"

build() {
  tar -czf app.tgz app/
}

checksum() {
  sha256sum app.tgz >app.tgz.sha256
}

build
checksum
# Upload the archive and its checksum.
curl -fsS -T app.tgz \
  "https://api.example.com/v1/${REPO}/releases/$1/assets"
```

The copy on line 18 is reported, with the line of the first:

```console
$ bashq check --rule hardcoded-uri release.sh
release.sh:18:3 note https://api.example.com/v1/ is written again (first on line 4): make it a constant [hardcoded-uri]

✗ 1 issue: hardcoded-uri 1 (1 file, 2 functions)
```

## How to fix it

Write the URL once, as a constant at the top, and build the others from
it.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
set -euo pipefail
# Publishes a release: creates it, then uploads its archive.
readonly API=https://api.example.com/v1
curl -fsS -X POST "${API}/${REPO}/releases" -d "{\"tag\": \"$1\"}"
curl -fsS -T app.tgz "${API}/${REPO}/releases/$1/assets"
```

```console
$ bashq check --rule hardcoded-uri release.sh
✓ No issues (1 file, 0 functions)
```

## What bashq reports

Each repetition after the first, on another line than the first. The
literal start of a word counts, up to its first expansion, so a base URL
followed by different expansions is reported too:

```bash file=download.sh
curl -O "https://x.io/dl/$v/app.tgz"
curl -O "https://x.io/dl/${w}.sig"
```

```console
$ bashq check --rule hardcoded-uri download.sh
download.sh:2:9 note https://x.io/dl/ is written again (first on line 1): make it a constant [hardcoded-uri]

✗ 1 issue: hardcoded-uri 1 (1 file, 0 functions)
```

## What is not reported

- two literal URLs that differ in their path (`https://x.io/dl/app.tgz`
  and `https://x.io/dl/app.sig`): they are two URLs;
- a scheme alone (`"http://$host/"`): it is no URL;
- heredoc bodies, which are text, and comments;
- a copy on the same line as the first.

```bash file=download.sh
curl -O https://x.io/dl/app.tgz
curl -O https://x.io/dl/app.sig
curl "http://$host/a"
curl "http://$host/b"
cat <<EOF
https://x.io/a
EOF
cat <<EOF
https://x.io/a
EOF
# https://x.io/b
# https://x.io/b
cp https://x.io/c https://x.io/c
```

```console
$ bashq check --rule hardcoded-uri download.sh
✓ No issues (1 file, 0 functions)
```
