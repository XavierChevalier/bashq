[Documentation](../../docs/README.md) › [Rules](../README.md) › `remote-code`

# remote-code

| Reports | Default |
| --- | --- |
| code downloaded and run at once: curl \| bash | on, error |

## Why is this an issue?

Code is downloaded and run in one go, without being read or checked. A
compromised or spoofed server, or a download cut halfway, runs on your
machine with your rights, often root. The severity is `error`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
curl -fsSL "$1" | bash
```

When the server sends `id -u >ran`, it runs at once, as the user who ran
the script: `ran` holds the caller's user id.

```text
install.sh:3:1 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
```

A download cut halfway runs its first half. The full script is
`rm -rf ./build/cache`; this server sends its first 14 bytes,
`rm -rf ./build`, then closes the connection. `bash` runs what came, and
the whole of `build` is gone, `build/release` included. curl reports the cut
(status 18, a partial file), but too late: the script exits with 18 after
the damage is done.

## How to fix it

Download to a file, check its checksum or signature, then run it. The
`|| exit 1` stops the script on a wrong checksum even without `set -e`.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
url="$1" expected_sha256="$2"
curl -fsSLo install.sh.download "$url"
echo "${expected_sha256}  install.sh.download" | sha256sum -c - >/dev/null || exit 1
bash install.sh.download
```

The checksum is the one of the script as published. The script runs it;
once the server sends something else, the check fails, the script exits
with 1 and nothing runs.

Without `set -e`, the `|| exit 1` alone stops the script; without either,
the tampered file runs.

## What bashq reports

- `curl … | bash`, `wget -O- … | sudo sh -s -- --yes`, through other
  stages too (`curl … | tee log | bash`), or into an interpreter reading
  its standard input (`| python3 -`);
- `bash <(curl …)`, `bash < <(curl …)`, `source <(curl …)`,
  `. <(wget -O- …)`;
- `eval "$(curl …)"`, `sh -c "$(curl …)"`.

```bash
#!/usr/bin/env bash
curl -fsSL "$1" | bash
wget -O- "$1" | sudo sh -s -- --yes
curl -fsSL "$1" | tee install.log | bash
curl -fsSL "$1" | python3 -
bash <(curl -fsSL "$1")
bash < <(curl -fsSL "$1")
source <(curl -fsSL "$1")
. <(wget -O- "$1")
eval "$(curl -fsSL "$1")"
sh -c "$(curl -fsSL "$1")"
```

bashq reports each line of this `forms.sh`. Each of them runs the
downloaded code: a downloaded `id -u >ran` creates `ran`, and a downloaded
Python script runs through `python3 -` (the forms with `wget` and `sudo`
are only checked with bashq).

## What is not reported

Downloading to a file and running that file, `curl … | jq`,
`curl … | python3 -m json.tool`, or `| bash -c '…'`, which does not run its
input.

```bash
#!/usr/bin/env bash
curl -fsSLo install.sh "$url"
bash install.sh
curl -fsSL "$url" | jq .
curl -fsSL "$url" | python3 -m json.tool
curl -fsSL "$url" | bash -c 'cat >install.sh'
```

bashq reports none of them. `bash -c '…'` runs its string, not its input:
`printf 'touch ran\n' | bash -c 'echo "not read"'` prints `not read` and
creates no `ran`.

## Resources

- [curl: `--fail`](https://curl.se/docs/manpage.html#-f)
- [GNU coreutils: sha256sum](https://www.gnu.org/software/coreutils/manual/html_node/sha2-utilities.html)
