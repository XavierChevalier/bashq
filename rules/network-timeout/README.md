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

<!--
A stand-in for a server that stopped answering: it accepts every
connection on 127.0.0.1, then never sends a byte.

```bash run requires=python3
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
export NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
cat >silent.py <<'PY'
import os, socket
s = socket.socket()
s.bind(("127.0.0.1", 0))
s.listen(64)
open("port.tmp", "w").write(str(s.getsockname()[1]))
os.rename("port.tmp", "port")
conns = []
while True:
    conns.append(s.accept()[0])
PY
python3 silent.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export PORT="$(<port)" URL="http://127.0.0.1:$(<port)/app.tgz"
```
-->

```bash file=sync.sh
#!/usr/bin/env bash
set -euo pipefail
curl -fsS "$1" -o app.tgz
echo "deployed"
```

The server at `$URL` accepts the connection, then says nothing, as a
server that hangs does. "Forever" is shown here as "still waiting when
`timeout` kills it", with status 124, a third of a second later:

```console requires=python3,curl
$ bashq check --rule network-timeout sync.sh
sync.sh:3:1 warning curl has no timeout: it hangs the script when the other end does not answer; add --max-time [network-timeout]

✗ 1 issue: network-timeout 1 (1 file, 0 functions)
$ timeout 0.3 bash sync.sh "$URL"; echo "exit status: $?"
exit status: 124
```

## How to fix it

`curl --max-time 30`, `wget --timeout=30`, `ssh -o ConnectTimeout=10`,
`nc -w 5`, or wrap the command: `timeout 60 rsync -a src/ host:dst/`.

### Compliant solution

```bash file=sync.sh
#!/usr/bin/env bash
set -euo pipefail
curl -fsS --max-time 0.3 "$1" -o app.tgz
echo "deployed"
```

curl gives up with 28, its status for a timeout, and `set -e` stops the
script, which can now report the failure:

```console requires=python3,curl
$ bashq check --rule network-timeout sync.sh
✓ No issues (1 file, 0 functions)
$ timeout 5 bash sync.sh "$URL" 2>/dev/null; echo "exit status: $?"
exit status: 28
$ timeout 5 curl -sS -m 0.3 "$URL" 2>/dev/null; echo "exit status: $?"
exit status: 28
$ timeout 0.3 curl -sS "$URL"; echo "exit status: $?"
exit status: 124
```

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

```bash file=connect.sh
curl -fsS --connect-timeout 1 "$1" -o app.tgz
```

```console requires=python3,curl
$ bashq check --rule network-timeout connect.sh
connect.sh:1:1 warning curl has no timeout: it hangs the script when the other end does not answer; add --max-time [network-timeout]

✗ 1 issue: network-timeout 1 (1 file, 0 functions)
$ timeout 0.3 curl -sS --connect-timeout 0.1 "$URL"; echo "exit status: $?"
exit status: 124
```

wget waits too, with a timeout on the connection or the name lookup; its
timeout options end it:

```console requires=python3,wget
$ timeout 0.3 wget -q -O /dev/null "$URL"; echo "exit status: $?"
exit status: 124
$ timeout 0.3 wget -q -O /dev/null --tries=1 --connect-timeout=0.1 "$URL"; echo "exit status: $?"
exit status: 124
$ timeout 0.3 wget -q -O /dev/null --tries=1 --dns-timeout=0.1 "$URL"; echo "exit status: $?"
exit status: 124
$ timeout 5 wget -q -O /dev/null --tries=1 --timeout=0.2 "$URL"; echo "exit status: $?"
exit status: 4
$ timeout 5 wget -q -O /dev/null --tries=1 -T 0.2 "$URL"; echo "exit status: $?"
exit status: 4
$ timeout 5 wget -q -O /dev/null --tries=1 --read-timeout=0.2 "$URL"; echo "exit status: $?"
exit status: 4
```

So does `nc`, until `-w` ends it:

```console requires=python3,nc
$ timeout 0.3 nc 127.0.0.1 "$PORT"; echo "exit status: $?"
exit status: 124
$ timeout 5 nc -w 1 127.0.0.1 "$PORT"; echo "exit status: $?"
exit status: 0
```

ssh waits for the server's greeting; `ConnectTimeout`, in any case, ends
it with ssh's error status, 255. `-F /dev/null` keeps any configuration
out:

```console requires=python3,ssh
$ timeout 0.3 ssh -F /dev/null -o BatchMode=yes -p "$PORT" 127.0.0.1 true; echo "exit status: $?"
exit status: 124
$ timeout 5 ssh -F /dev/null -o BatchMode=yes -o ConnectTimeout=1 -p "$PORT" 127.0.0.1 true 2>err.txt; echo "exit status: $?"; grep -q "timed out" err.txt && echo "ssh: timed out"
exit status: 255
ssh: timed out
$ timeout 5 ssh -F /dev/null -o BatchMode=yes -oconnecttimeout=1 -p "$PORT" 127.0.0.1 true 2>/dev/null; echo "exit status: $?"
exit status: 255
```

rsync to a daemon waits, `--contimeout` or not; `--timeout` ends it, and
so does `ConnectTimeout` given to its ssh:

```console requires=python3,rsync,ssh
$ timeout 0.3 rsync -a "rsync://127.0.0.1:$PORT/module/" dst/ 2>/dev/null; echo "exit status: $?"
exit status: 124
$ timeout 1.5 rsync -a --contimeout=1 "rsync://127.0.0.1:$PORT/module/" dst/ 2>/dev/null; echo "exit status: $?"
exit status: 124
$ timeout 5 rsync -a --timeout=1 "rsync://127.0.0.1:$PORT/module/" dst/ >/dev/null 2>&1; echo "exit status: $?"
exit status: 30
$ timeout 5 rsync -a -e "ssh -F /dev/null -o BatchMode=yes -o ConnectTimeout=1 -p $PORT" 127.0.0.1:x dst/ >/dev/null 2>&1; echo "exit status: $?"
exit status: 255
```

## What is not reported

A command run through `timeout 30 …` has its timeout and is not reported.
Through `sudo`, `env` and the other wrappers it is checked like any other.
Settings in `~/.curlrc`, `~/.wgetrc` or `~/.ssh/config` cannot be seen
from the script: they depend on the machine, so bashq asks for the option
on the command line, where every run gets it.

A command the file replaces, by a function of the same name or a bashx
mock (`mock ssh`, `test::mock_command curl`), is not the real one and is
not reported.

```bash file=fixes.sh
wget --timeout=30 "$1"
ssh -o ConnectTimeout=10 host true
nc -w 5 host 22
timeout 60 rsync -a src/ host:dst/
```

```console
$ bashq check --rule network-timeout fixes.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [curl manual: `--max-time`](https://curl.se/docs/manpage.html#-m)
- [GNU Wget manual: Download Options](https://www.gnu.org/software/wget/manual/wget.html#Download-Options),
  `--timeout` and `--tries`
- [ssh_config(5)](https://man.openbsd.org/ssh_config), `ConnectTimeout`
- [GNU coreutils: `timeout`](https://www.gnu.org/software/coreutils/manual/html_node/timeout-invocation.html)
