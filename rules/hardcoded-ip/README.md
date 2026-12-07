[Documentation](../../docs/README.md) › [Rules](../README.md) › `hardcoded-ip`

# hardcoded-ip

| Reports | Default |
| --- | --- |
| an IP address written in the code | on |

## Why is this an issue?

An IP address is written in the code: in an argument, an assignment, a URL
or a heredoc body. The script then reaches that host whatever its
environment says: it cannot run against staging, a test copy or a new
host, and when the host moves, every copy of the address has to be found.

### Noncompliant code example

`ssh` is a stand-in that writes what it was asked to the dump: nothing
leaves the machine.

<!--
```bash file=bin/ssh mode=755
#!/bin/sh
echo "ssh $*"
```
-->

```bash file=backup.sh
#!/usr/bin/env bash
set -euo pipefail
# Backs up the database.
out="backup.sql"
# The dump runs on the database host.
ssh 10.0.4.12 pg_dump app >"${out}"
```

The environment names a staging host; the script goes to the written one:

```console
$ bashq check --rule hardcoded-ip backup.sh
backup.sh:6:5 warning 10.0.4.12 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]

✗ 1 issue: hardcoded-ip 1 (1 file, 0 functions)
$ export PATH="$PWD/bin:$PATH"
$ DB_HOST=db.staging.example.com bash backup.sh && cat backup.sql
ssh 10.0.4.12 pg_dump app
```

## How to fix it

Take the address from the environment or a configuration file
(`db_host="${DB_HOST:?}"`), or use a DNS name.

### Compliant solution

```bash file=backup.sh
#!/usr/bin/env bash
set -euo pipefail
# Backs up the database.
out="backup.sql"
db_host="${DB_HOST:?}"
ssh "${db_host}" pg_dump app >"${out}"
```

The script goes to the host the environment names, and without one, it
stops before `ssh`:

```console
$ bashq check --rule hardcoded-ip backup.sh
✓ No issues (1 file, 0 functions)
$ DB_HOST=db.staging.example.com bash backup.sh && cat backup.sql
ssh db.staging.example.com pg_dump app
$ rm backup.sql; bash backup.sh; echo "exit status: $?"; ls backup.sql 2>/dev/null
…DB_HOST: parameter null or not set
exit status: 1
```

## What bashq reports

IPv4 and IPv6 addresses, read on the syntax tree: in arguments,
assignments, URLs, quoted words and heredoc bodies. One finding per line:
on line 8, the second address is not reported.

```bash file=hosts.sh
db=10.0.4.12
curl "http://10.0.0.5:8080/health"
cat <<EOF
host 10.1.2.3
EOF
ping -c1 2a00:1450:4007::1
ssh 'admin@172.16.0.9'
rsync 10.0.0.1:/a 10.0.0.2:/b
```

```console
$ bashq check --rule hardcoded-ip hosts.sh
hosts.sh:1:4 warning 10.0.4.12 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]
hosts.sh:2:7 warning 10.0.0.5 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]
hosts.sh:4:1 warning 10.1.2.3 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]
hosts.sh:6:10 warning 2a00:1450:4007::1 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]
hosts.sh:7:5 warning 172.16.0.9 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]
hosts.sh:8:7 warning 10.0.0.1 is an IP address written in the code: take it from the configuration, or use a DNS name [hardcoded-ip]

✗ 6 issues: hardcoded-ip 6 (1 file, 0 functions)
```

## What is not reported

- addresses that mean the same on every host: `0.0.0.0`, `127.x.x.x`,
  `255.x.x.x` and netmasks, the cloud metadata address `169.254.169.254`,
  `::`, `::1`;
- the documentation ranges: `192.0.2.x`, `198.51.100.x`, `203.0.113.x`,
  `2001:db8::`;
- versions: a number after a `v`, a letter, `-` or `_` (`v1.2.3.4`,
  `app-1.2.3.4.tgz`), the value of an option or a variable named like a
  version (`--version 2.0.0.1`, `VERSION=1.2.3.4`);
- what is not an address: `12:30:45`, MAC addresses, `a::b` function names;
- comments.

```bash file=hosts.sh
bind 0.0.0.0
curl http://127.0.0.1:8080
mask=255.255.255.0
b=255.255.255.255
curl http://169.254.169.254/latest/meta-data
ping ::1
listen ::
host 192.0.2.10
host 198.51.100.7
host 203.0.113.5
host 2001:db8::1
tag=v1.2.3.4
curl -O app-1.2.3.4.tgz
tool --version 2.0.0.1
VERSION=1.2.3.4
at 12:30:45
ip link set eth0 address aa:bb:cc:dd:ee:ff
a::b() { :; }
# the old host: 10.0.4.12
```

```console
$ bashq check --rule hardcoded-ip hosts.sh
✓ No issues (1 file, 1 function)
```

`a::b` is a function name bash accepts:

```console
$ bash -c 'a::b() { echo called; }; a::b'
called
```

## Resources

- [RFC 5737: IPv4 Address Blocks Reserved for Documentation](https://www.rfc-editor.org/rfc/rfc5737)
- [RFC 3849: IPv6 Address Prefix Reserved for Documentation](https://www.rfc-editor.org/rfc/rfc3849)
