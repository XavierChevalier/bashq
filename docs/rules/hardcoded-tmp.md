[Documentation](../README.md) › [Rules](README.md) › `hardcoded-tmp`

# hardcoded-tmp

| Reports | Default |
| --- | --- |
| a fixed path in /tmp, which any user can create first | on |

A path inside `/tmp`, `/var/tmp` or `/dev/shm` is written in the code:
`/tmp/app.log`, `"/tmp/build-$$"`. Every user can write there: another one
can create the file first, as a link to one of your files that the script
then overwrites, or as a file of theirs that it then reads. (Linux's
`fs.protected_symlinks` and `fs.protected_regular`, on in most
distributions, refuse to follow such a link or to write to such a file:
the script then fails instead.) Two runs at once also share it.

```text
release.sh:5:9 warning /tmp/release.lock is a fixed path in /tmp, where any user can create it first: make it with mktemp [hardcoded-tmp]
```

Arguments, assignments and redirections are checked. Not reported: the
directories themselves (`cd /tmp`, `mktemp -p /tmp`), `mktemp`'s templates
(`mktemp /tmp/app.XXXXXX`), the default of an expansion
(`${TMPDIR:-/tmp}`), paths built from a variable (`"$tmp/out"`), and
heredoc bodies, which are text.

**Fix it.**

```bash
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT
echo x >"${tmp}/out.log"
```
