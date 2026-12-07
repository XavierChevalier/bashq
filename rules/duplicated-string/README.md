[Documentation](../../docs/README.md) › [Rules](../README.md) › `duplicated-string`

# duplicated-string

| Reports | Default |
| --- | --- |
| the same string written several times: make it a constant | on, max 2, note |

## Why is this an issue?

The same string is written more times than the max (default 2) in a file:
a path, a host, a message. Changing it means finding every copy, and a copy
that is missed, or mistyped, still runs. A constant names the value once.
Bash runs a copy and a constant the same: this is a convention.

### Noncompliant code example

```bash file=release.sh
#!/usr/bin/env bash
cp build.tgz /srv/app/current
ls /srv/app/current
chmod -R go-w /srv/app/current
```

```console
$ bashq check --rule duplicated-string release.sh
release.sh:4:15 note "/srv/app/current" is written 3 times (first on line 2): make it a constant (max 2) [duplicated-string]

✗ 1 issue: duplicated-string 1 (1 file, 0 functions)
```

## How to fix it

Name the value once, `readonly CURRENT=/srv/app/current`, then write
`"${CURRENT}"`.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
readonly CURRENT=/srv/app/current
cp build.tgz "${CURRENT}"
ls "${CURRENT}"
chmod -R go-w "${CURRENT}"
```

```console
$ bashq check --rule duplicated-string release.sh
✓ No issues (1 file, 0 functions)
```

## What bashq reports

A string counts when it has no expansion and is at least 10 characters
long, as the argument of a command, an assigned value, or the target of a
redirection:

```bash file=counted.sh
#!/usr/bin/env bash
log=/var/log/app.log
echo started >/var/log/app.log
tail /var/log/app.log
```

```console
$ bashq check --rule duplicated-string counted.sh
counted.sh:4:6 note "/var/log/app.log" is written 3 times (first on line 2): make it a constant (max 2) [duplicated-string]

✗ 1 issue: duplicated-string 1 (1 file, 0 functions)
```

Each occurrence after the max is reported, with the line of the first one,
so a baseline row tolerates a number of extra copies per function:

```bash file=copies.sh
#!/usr/bin/env bash
cp build.tgz /srv/app/current
ls /srv/app/current
chmod -R go-w /srv/app/current
du -sh /srv/app/current
```

```console
$ bashq check --rule duplicated-string copies.sh
copies.sh:4:15 note "/srv/app/current" is written 3 times (first on line 2): make it a constant (max 2) [duplicated-string]
copies.sh:5:8 note "/srv/app/current" is written 4 times (first on line 2): make it a constant (max 2) [duplicated-string]

✗ 2 issues: duplicated-string 2 (1 file, 0 functions)
```

## What is not reported

The command name itself (`journalctl_tail`), options (`--no-pager`), URLs
(see [`hardcoded-uri`](../hardcoded-uri/README.md)), strings with an expansion,
strings shorter than 10 characters, and heredoc bodies:

```bash file=exempt.sh
#!/usr/bin/env bash
journalctl_tail --no-pager https://example.com/a "${dir}/app/current" short.txt
journalctl_tail --no-pager https://example.com/a "${dir}/app/current" short.txt
journalctl_tail --no-pager https://example.com/a "${dir}/app/current" short.txt
cat <<EOF
/srv/app/current
/srv/app/current
/srv/app/current
EOF
```

```console
$ bashq check --rule duplicated-string exempt.sh
✓ No issues (1 file, 0 functions)
```
