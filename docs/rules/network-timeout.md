[Documentation](../README.md) › [Rules](README.md) › `network-timeout`

# network-timeout

| Reports | Default |
| --- | --- |
| a network command has no timeout | on |

A network command has no timeout. The day the other end stops answering, a
dropped connection or a firewall that swallows packets, it waits forever
(wget, for hours: its defaults are 20 tries of 15 minutes), and so does
the script: a deploy or a CI job hangs until someone kills it.

```text
sync.sh:14:3 warning ssh has no timeout: it hangs the script when the other end does not answer; add -o ConnectTimeout=10 [network-timeout]
```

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

A command run through `timeout 30 …` has its timeout and is not reported.
Through `sudo`, `env` and the other wrappers it is checked like any other.
Settings in `~/.curlrc`, `~/.wgetrc` or `~/.ssh/config` cannot be seen
from the script: they depend on the machine, so bashq asks for the option
on the command line, where every run gets it.

A command the file replaces, by a function of the same name or a bashx
mock (`mock ssh`, `test::mock_command curl`), is not the real one and is
not reported.

**Fix it.** `curl --max-time 30`, `wget --timeout=30`,
`ssh -o ConnectTimeout=10`, `nc -w 5`, or wrap the command:
`timeout 60 rsync -a src/ host:dst/`.
