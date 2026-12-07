[Documentation](../README.md) › [Rules](README.md) › `hardcoded-ip`

# hardcoded-ip

| Reports | Default |
| --- | --- |
| an IP address written in the code | on |

An IP address is written in the code: in an argument, an assignment, a URL
or a heredoc body. When the host moves, every copy has to be found, and the
script cannot run against another environment.

```text
backup.sh:6:5 warning 10.0.4.12 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]
```

IPv4 and IPv6 addresses are read on the syntax tree, so comments are not
read. Not reported: addresses that mean the same on every host (`0.0.0.0`,
`127.x.x.x`, `255.x.x.x` and netmasks, the cloud metadata address
`169.254.169.254`, `::`, `::1`), the documentation ranges (`192.0.2.x`,
`198.51.100.x`, `203.0.113.x`, `2001:db8::`), and versions: a number after a
`v`, a letter, `-` or `_` (`v1.2.3.4`, `app-1.2.3.4.tgz`), the value of an
option or a variable named like a version (`--version 2.0.0.1`,
`VERSION=1.2.3.4`). `12:30:45`, MAC addresses and `a::b` function names are
not addresses. One finding per line.

**Fix it.** Take the address from the environment or a configuration file
(`db_host="${DB_HOST:?}"`), or use a DNS name.
