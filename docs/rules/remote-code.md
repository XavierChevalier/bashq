[Documentation](../README.md) › [Rules](README.md) › `remote-code`

# remote-code

| Reports | Default |
| --- | --- |
| code downloaded and run at once: curl \| bash | on, error |

Code is downloaded and run in one go, without being read or checked:

- `curl … | bash`, `wget -O- … | sudo sh -s -- --yes`, through other
  stages too (`curl … | tee log | bash`), or into an interpreter reading
  its standard input (`| python3 -`);
- `bash <(curl …)`, `bash < <(curl …)`, `source <(curl …)`,
  `. <(wget -O- …)`;
- `eval "$(curl …)"`, `sh -c "$(curl …)"`.

```text
install.sh:8 error downloaded code runs unread: download it to a file, check its checksum or signature, then run it [remote-code]
```

A compromised or spoofed server, or a download cut halfway, runs on your
machine with your rights, often root. The severity is `error`.

Downloading to a file and running that file is not reported, nor is
`curl … | jq`, `curl … | python3 -m json.tool`, or `| bash -c '…'`, which
does not run its input.

**Fix it.**

```bash
curl -fsSLo install.sh "https://example.com/install-${version}.sh"
echo "${expected_sha256}  install.sh" | sha256sum -c - || exit 1
bash install.sh
```

The `|| exit 1` stops the script on a wrong checksum even without
`set -e`.
