[Documentation](../../docs/README.md) › [Rules](../README.md) › `network-timeout`

# network-timeout

| Reports | Default |
| --- | --- |
| a network command has no timeout | on |

## Why is this an issue?

A network command has no timeout. The day the other end stops answering, a
dropped connection or a firewall that swallows packets, it waits forever
(wget, for hours: its defaults are 20 tries of 15 minutes), and so does
the script: a deploy or a CI job hangs until someone kills it.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
curl -fsS "$1" -o app.tgz
echo "deployed"
```

Against a server that accepts the connection, then never sends a byte, as
a server that hangs does, curl waits, and the script with it, until
something outside kills it. bashq reports the call:

```text
sync.sh:3:1 warning curl has no timeout: it hangs the script when the other end does not answer; add --max-time [network-timeout]
```

## How to fix it

`curl --max-time 30`, `wget --timeout=30`, `ssh -o ConnectTimeout=10`,
`nc -w 5`, or wrap the command: `timeout 60 rsync -a src/ host:dst/`.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --max-time 30 "$1" -o app.tgz
echo "deployed"
```

When the time is up, curl gives up with 28, its status for a timeout, and
`set -e` stops the script with that status, which a caller or a CI job
can now report. `-m` is the short form of `--max-time`; `timeout` around
the command ends it too, with 124.

## What bashq reports

| Command | Counts as a timeout |
| --- | --- |
| `curl` | `--max-time`, `-m` |
| `wget` | `--timeout`, `-T`, `--read-timeout` |
| `ssh`, `scp`, `sftp` | `-o ConnectTimeout=…`, in any case and spelling (`-oConnectTimeout=5`) |
| `rsync`, only with a remote path (`host:path`, `host::module`, `rsync://`) | `--timeout`, or `-e 'ssh -o ConnectTimeout=…'` |
| `nc`, `ncat`, `netcat` | `-w` (`ncat`: also `-i`, `--wait`, `--idle-timeout`); `-l` listens, and waits on purpose |

A timeout on the connection alone does not count: curl's and wget's
`--connect-timeout`, wget's `--dns-timeout`, rsync's `--contimeout`. A
server that accepts the connection, then does not answer, still hangs the
command. ssh's `ConnectTimeout` counts: it covers the SSH handshake too.
bashq reports this line:

```bash
curl -fsS --connect-timeout 1 "$1" -o app.tgz
```

Against the silent server, each command waits without its timeout:

- wget waits, with `--connect-timeout` or `--dns-timeout` too; `--timeout`,
  `-T` and `--read-timeout` end it, with 4, its status for a network
  failure;
- `nc` waits until `-w` ends it;
- ssh waits for the server's greeting; `ConnectTimeout`, in any case
  (`-oconnecttimeout=1`), ends it with ssh's error status, 255, and a
  message that the connection timed out;
- rsync to a daemon waits, `--contimeout` or not; `--timeout` ends it,
  with 30, its status for a timeout, and so does `ConnectTimeout` given to
  its ssh with `-e`, with 255.

## What is not reported

A command run through `timeout 30 …` has its timeout and is not reported.
Through `sudo`, `env` and the other wrappers it is checked like any other.
Settings in `~/.curlrc`, `~/.wgetrc` or `~/.ssh/config` cannot be seen
from the script: they depend on the machine, so bashq asks for the option
on the command line, where every run gets it.

A command the file replaces, by a function of the same name or a bashx
mock (`mock ssh`, `test::mock_command curl`), is not the real one and is
not reported.

bashq reports none of these lines:

```bash
wget --timeout=30 "$1"
ssh -o ConnectTimeout=10 host true
nc -w 5 host 22
timeout 60 rsync -a src/ host:dst/
```

## Resources

- [curl manual: `--max-time`](https://curl.se/docs/manpage.html#-m)
- [GNU Wget manual: Download Options](https://www.gnu.org/software/wget/manual/wget.html#Download-Options),
  `--timeout` and `--tries`
- [ssh_config(5)](https://man.openbsd.org/ssh_config), `ConnectTimeout`
- [GNU coreutils: `timeout`](https://www.gnu.org/software/coreutils/manual/html_node/timeout-invocation.html)
