[Documentation](../README.md) › [Rules](README.md) › `source-from-untrusted`

# source-from-untrusted

| Reports | Default |
| --- | --- |
| a file in /tmp or the current directory is sourced | on |

`source` or `.` reads a file that is not under the script's control:

- a file in `/tmp`, `/var/tmp` or `/dev/shm`, where any user can create it
  first, with the code they want;
- a relative path, `source ./lib.sh`, `. lib/net.sh`, `source "lib/$name.sh"`,
  which resolves from the current directory, not from the script's: run
  from elsewhere, the script reads another file, or the one an attacker
  left there. A bare name (`. config.sh`) is searched in the `PATH` first.

```text
release.sh:4:1 warning . sources lib/net.sh from the current directory, not from the script's: anchor it, . "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh" [source-from-untrusted]
```

Not reported: absolute paths (`/etc/os-release`), the home directory
(`~/.bashrc`), and paths that start with an expansion, which anchor the file
to the script or are not judged: `"$(dirname "$0")/lib.sh"`,
`"${BASH_SOURCE%/*}/lib.sh"`, `"$SCRIPT_DIR/lib.sh"`, `"$HOME/.env"`.

**Fix it.** Anchor the path to the script:
`source "$(dirname "${BASH_SOURCE[0]}")/lib/net.sh"`. The shorter
`"${BASH_SOURCE%/*}/lib/net.sh"` fails when the script is run as
`bash release.sh` from its own directory: `${BASH_SOURCE%/*}` is then
`release.sh` itself. Keep the files it sources in directories only their owner can write.
