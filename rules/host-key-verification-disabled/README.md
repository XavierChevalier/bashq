[Documentation](../../docs/README.md) › [Rules](../README.md) › `host-key-verification-disabled`

# host-key-verification-disabled

| Reports | Default |
| --- | --- |
| SSH host keys are not checked: StrictHostKeyChecking=no | on, error |

## Why is this an issue?

ssh, or a tool that runs it, is told not to check the host key. The first
connection then trusts whoever answers, and so does every later one: a
machine in the middle gets the session, the commands and the files. The
severity is `error`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Starts the release on the deploy host.
set -euo pipefail

host="deploy.example.com"
echo "releasing on ${host}"

ssh -o StrictHostKeyChecking=no "${host}" 'echo release started'
```

bashq reports the option. If an impostor answers for `deploy.example.com`,
the script runs its command on it, and succeeds. It does even when
`known_hosts` holds the real host's key: ssh warns that the key has
changed (`REMOTE HOST IDENTIFICATION HAS CHANGED`), and goes on.

```text
sync.sh:8:8 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
```

## How to fix it

Record the host key once, after checking its fingerprint, and commit or
provision the `known_hosts` file; then leave checking on:

```bash
ssh-keyscan -t ed25519 deploy.example.com >> ~/.ssh/known_hosts
ssh-keygen -lf ~/.ssh/known_hosts   # compare with the fingerprint the host's admin published
```

### Compliant solution

```bash
#!/usr/bin/env bash
# Starts the release on the deploy host.
set -euo pipefail

host="deploy.example.com"
echo "releasing on ${host}"

ssh "${host}" 'echo release started'
```

The impostor's key is not the one recorded, nor any recorded key: ssh
refuses it with status 255 (`Host key verification failed.` when no key is
recorded, `REMOTE HOST IDENTIFICATION HAS CHANGED` when another one is),
and the command never reaches it. A key recorded with `ssh-keyscan` lets
the real host in, and still keeps the impostor out; the fingerprint
`ssh-keygen -lf` prints is that of the real host's key, to compare with
the one its admin published.

## What bashq reports

In the arguments of `ssh`, `scp`, `sftp`, `autossh`, `sshfs`, `rsync` (in
`-e "ssh -o …"`), `mosh` and `git`, and in the value of `GIT_SSH_COMMAND`
and `RSYNC_RSH`, also through `sudo`:

- `StrictHostKeyChecking=no` (or `off`, `false`, `StrictHostKeyChecking
  no`, glued `-oStrictHostKeyChecking=no`);
- `UserKnownHostsFile=/dev/null`, which forgets every key: each connection
  is a first one, trusted with `accept-new`, asked about again on a
  terminal (without one, it is refused).

One finding per command, even when it has both options.

```bash
scp -o StrictHostKeyChecking=off app.tar.gz deploy@host:/srv
sftp -oStrictHostKeyChecking=no deploy@host
ssh -o "StrictHostKeyChecking no" host true
ssh -o UserKnownHostsFile=/dev/null host true
rsync -e "ssh -o StrictHostKeyChecking=false" -a dist/ host:/srv
GIT_SSH_COMMAND="ssh -o StrictHostKeyChecking=no" git pull
export RSYNC_RSH="ssh -o UserKnownHostsFile=/dev/null"
sudo ssh -o StrictHostKeyChecking=no host true
```

With `UserKnownHostsFile=/dev/null`, `accept-new` trusts a new key at
every connection, two impostors with two keys alike, and records nothing;
without `accept-new` and without a terminal, ssh refuses
(`Host key verification failed.`).

## What is not reported

- `StrictHostKeyChecking=yes`, which refuses a host whose key is not
  recorded;
- `StrictHostKeyChecking=accept-new`, which trusts a host on the first
  connection only, records its key, and still rejects a changed key;
- text: `echo 'ssh -o StrictHostKeyChecking=no'`.

```bash
ssh -o StrictHostKeyChecking=accept-new host true
ssh -o StrictHostKeyChecking=yes host true
echo 'ssh -o StrictHostKeyChecking=no'
```

Both refuse with status 255 where they should: `yes` an unrecorded host
(`Host key verification failed.`), `accept-new` a host whose recorded key
has changed (`REMOTE HOST IDENTIFICATION HAS CHANGED`); the command never
runs.

## Resources

- [OpenSSH: ssh_config(5)](https://man.openbsd.org/ssh_config):
  `StrictHostKeyChecking`, `UserKnownHostsFile`.
- [OpenSSH: ssh-keyscan(1)](https://man.openbsd.org/ssh-keyscan)
