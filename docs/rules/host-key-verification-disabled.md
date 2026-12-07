[Documentation](../README.md) › [Rules](README.md) › `host-key-verification-disabled`

# host-key-verification-disabled

| Reports | Default |
| --- | --- |
| SSH host keys are not checked: StrictHostKeyChecking=no | on, error |

ssh, or a tool that runs it, is told not to check the host key. The first
connection then trusts whoever answers, and so does every later one: a
machine in the middle gets the session, the commands and the files. The
severity is `error`.

```text
sync.sh:8:8 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
```

Reported in the arguments of `ssh`, `scp`, `sftp`, `autossh`, `sshfs`,
`rsync` (in `-e "ssh -o …"`), `mosh` and `git`, and in the value of
`GIT_SSH_COMMAND` and `RSYNC_RSH`: `StrictHostKeyChecking=no` (or `off`,
`false`, `StrictHostKeyChecking no`, glued `-oStrictHostKeyChecking=no`)
and `UserKnownHostsFile=/dev/null`, which forgets every key: each
connection is a first one, trusted with `accept-new`, asked about again on
a terminal (without one, it is refused). One finding per command.

Not reported: `StrictHostKeyChecking=accept-new`, which trusts a host on
the first connection only and still rejects a changed key, and `=yes`.

**Fix it.** Record the host key once, after checking its fingerprint, and
commit or provision the `known_hosts` file:

```bash
ssh-keyscan -t ed25519 deploy.example.com >> ~/.ssh/known_hosts
ssh-keygen -lf ~/.ssh/known_hosts   # compare with the fingerprint the host's admin published
```
