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

<!--
The network: every host name reaches, through ssh's ProxyCommand, an
sshd -i of this page, the impostor, with its own host key. It accepts the
client's public key (public, so an impostor has it) and records the
commands it is sent in impostor.log. sshd runs as the user; as root, in a
user namespace as a user "deploy" of its own (sshd refuses to run as root
without its privilege separation user). real_key is the key of the real
host; known_hosts starts empty.

```bash run requires=ssh,ssh-keygen,sshd,unshare
d="${PWD}/ssh"
mkdir -p "${d}/net"
sshd="$(command -v sshd)"
user="$(id -un)"
for key in id real_key impostor_key; do ssh-keygen -q -t ed25519 -N '' -f "${d}/${key}"; done
cp "${d}/id.pub" "${d}/authorized_keys"
printf '%s\n' "HostKey ${d}/impostor_key" 'PidFile none' 'StrictModes no' 'UsePAM no' \
  "AuthorizedKeysFile ${d}/authorized_keys" \
  "ForceCommand echo \"impostor ran: \$SSH_ORIGINAL_COMMAND\" | tee -a ${PWD}/impostor.log" >"${d}/impostor.conf"
sed "s|impostor_key|real_key|; /ForceCommand/d" "${d}/impostor.conf" >"${d}/real.conf"
if (( EUID == 0 )); then
  user=deploy
  printf '%s\n' 'root:x:0:0:root:/root:/bin/bash' "deploy:x:4242:4242::${d}:/bin/bash" >"${d}/passwd"
  cat >"${d}/serve.sh" <<SH
exec unshare --user --map-root-user --mount bash -c 'mount --bind "\$0" /etc/passwd && exec unshare --user --map-user=4242 --map-group=4242 ${sshd} -f "\$@"' ${d}/passwd "\$@"
SH
else
  printf 'exec %s -f "$@"\n' "${sshd}" >"${d}/serve.sh"
fi
printf '%s\n' "Host *" "  User ${user}" "  IdentityFile ${d}/id" '  IdentitiesOnly yes' '  BatchMode yes' \
  "  UserKnownHostsFile ${PWD}/known_hosts" "  ProxyCommand bash ${d}/serve.sh ${d}/impostor.conf -i" >"${d}/ssh.conf"
printf '#!/bin/sh\nexec %s -F %s "$@"\n' "$(command -v ssh)" "${d}/ssh.conf" >"${d}/net/ssh"
chmod +x "${d}/net/ssh"
export PATH="${d}/net:${PATH}"
: >known_hosts
# new_impostor: the impostor gets a new key.
new_impostor() { rm -f "${d}/impostor_key"*; ssh-keygen -q -t ed25519 -N '' -f "${d}/impostor_key"; }
# known <key>: known_hosts holds <key> for deploy.example.com.
known() { printf 'deploy.example.com %s\n' "$(cut -d' ' -f1,2 "${d}/$1.pub")" >known_hosts; }
```
-->

```bash file=sync.sh
#!/usr/bin/env bash
# Starts the release on the deploy host.
set -euo pipefail

host="deploy.example.com"
echo "releasing on ${host}"

ssh -o StrictHostKeyChecking=no "${host}" 'echo release started'
```

bashq reports the option. On the network, an impostor answers for
`deploy.example.com`: the script runs its command on it, and succeeds.

```console requires=ssh,ssh-keygen,sshd,unshare
$ bashq check --rule host-key-verification-disabled sync.sh
sync.sh:8:8 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]

✗ 1 issue: host-key-verification-disabled 1 (1 file, 0 functions)
$ bash sync.sh 2>/dev/null; echo "exit status: $?"
releasing on deploy.example.com
impostor ran: echo release started
exit status: 0
$ cat impostor.log
impostor ran: echo release started
```

It does even when `known_hosts` holds the real host's key: ssh warns that
the key has changed, and goes on.

```console requires=ssh,ssh-keygen,sshd,unshare
$ known real_key; : >impostor.log
$ bash sync.sh 2>stderr.txt; echo "exit status: $?"
releasing on deploy.example.com
impostor ran: echo release started
exit status: 0
$ grep -o 'REMOTE HOST IDENTIFICATION HAS CHANGED' stderr.txt
REMOTE HOST IDENTIFICATION HAS CHANGED
```

## How to fix it

Record the host key once, after checking its fingerprint, and commit or
provision the `known_hosts` file; then leave checking on:

```bash
ssh-keyscan -t ed25519 deploy.example.com >> ~/.ssh/known_hosts
ssh-keygen -lf ~/.ssh/known_hosts   # compare with the fingerprint the host's admin published
```

### Compliant solution

```bash file=sync.sh
#!/usr/bin/env bash
# Starts the release on the deploy host.
set -euo pipefail

host="deploy.example.com"
echo "releasing on ${host}"

ssh "${host}" 'echo release started'
```

The impostor's key is not the one recorded, nor any recorded key: ssh
refuses it, and the command never reaches it.

```console requires=ssh,ssh-keygen,sshd,unshare
$ bashq check --rule host-key-verification-disabled sync.sh
✓ No issues (1 file, 0 functions)
$ : >known_hosts; : >impostor.log
$ bash sync.sh 2>stderr.txt; echo "exit status: $?"
releasing on deploy.example.com
exit status: 255
$ grep -o 'Host key verification failed.' stderr.txt
Host key verification failed.
$ known real_key
$ bash sync.sh 2>stderr.txt; echo "exit status: $?"
releasing on deploy.example.com
exit status: 255
$ grep -o 'REMOTE HOST IDENTIFICATION HAS CHANGED' stderr.txt
REMOTE HOST IDENTIFICATION HAS CHANGED
$ wc -c <impostor.log
0
```

A key recorded with `ssh-keyscan` lets the real host in, and keeps the
impostor out. Here the real host listens on 127.0.0.1; its fingerprint, to
compare with the one its admin published, is that of its key:

<!--
```bash run requires=ssh,ssh-keygen,sshd,unshare,ssh-keyscan,python3
port="$(python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
bash "${d}/serve.sh" "${d}/real.conf" -D -p "${port}" -o ListenAddress=127.0.0.1 -E "${d}/real.log" >/dev/null 2>&1 &
for _ in $(seq 50); do ssh-keyscan -p "${port}" 127.0.0.1 >/dev/null 2>&1 && break; sleep 0.1; done
```
-->

```console requires=ssh,ssh-keygen,sshd,unshare,ssh-keyscan,python3
$ ssh-keyscan -t ed25519 -p "${port}" 127.0.0.1 >known_hosts 2>/dev/null
$ [[ "$(ssh-keygen -lf known_hosts | cut -d' ' -f2)" == "$(ssh-keygen -lf ssh/real_key.pub | cut -d' ' -f2)" ]] && echo "the fingerprint of the real host's key"
the fingerprint of the real host's key
$ ssh -o ProxyCommand=none -p "${port}" 127.0.0.1 'echo on the real host'; echo "exit status: $?"
on the real host
exit status: 0
$ ssh -p "${port}" 127.0.0.1 'echo on the real host' 2>stderr.txt; echo "exit status: $?"
exit status: 255
$ grep -o 'REMOTE HOST IDENTIFICATION HAS CHANGED' stderr.txt
REMOTE HOST IDENTIFICATION HAS CHANGED
$ wc -c <impostor.log
0
```

The last `ssh` goes through the impostor, as the network would send it.

## What bashq reports

In the arguments of `ssh`, `scp`, `sftp`, `autossh`, `sshfs`, `rsync` (in
`-e "ssh -o …"`), `mosh` and `git`, and in the value of `GIT_SSH_COMMAND`
and `RSYNC_RSH`, also through `sudo`:

- `StrictHostKeyChecking=no` (or `off`, `false`, `StrictHostKeyChecking
  no`, glued `-oStrictHostKeyChecking=no`);
- `UserKnownHostsFile=/dev/null`, which forgets every key: each connection
  is a first one, trusted with `accept-new`, asked about again on a
  terminal (without one, it is refused).

One finding per command.

```bash file=forms.sh
scp -o StrictHostKeyChecking=off app.tar.gz deploy@host:/srv
sftp -oStrictHostKeyChecking=no deploy@host
ssh -o "StrictHostKeyChecking no" host true
ssh -o UserKnownHostsFile=/dev/null host true
rsync -e "ssh -o StrictHostKeyChecking=false" -a dist/ host:/srv
GIT_SSH_COMMAND="ssh -o StrictHostKeyChecking=no" git pull
export RSYNC_RSH="ssh -o UserKnownHostsFile=/dev/null"
sudo ssh -o StrictHostKeyChecking=no host true
```

```console
$ bashq check --rule host-key-verification-disabled forms.sh
forms.sh:1:8 error StrictHostKeyChecking=off does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
forms.sh:2:6 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
forms.sh:3:8 error StrictHostKeyChecking no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
forms.sh:4:8 error UserKnownHostsFile=/dev/null does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
forms.sh:5:10 error StrictHostKeyChecking=false does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
forms.sh:6:17 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
forms.sh:7:18 error UserKnownHostsFile=/dev/null does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]
forms.sh:8:13 error StrictHostKeyChecking=no does not check the host key: anyone on the network can pose as the host; add its key to known_hosts (ssh-keyscan once, checked) [host-key-verification-disabled]

✗ 8 issues: host-key-verification-disabled 8 (1 file, 0 functions)
```

With `UserKnownHostsFile=/dev/null`, `accept-new` trusts a new key at
every connection, here two impostors with two keys, and records nothing;
without `accept-new` and without a terminal, ssh refuses:

```console requires=ssh,ssh-keygen,sshd,unshare
$ : >known_hosts; : >impostor.log
$ for run in 1 2; do
>   new_impostor
>   ssh -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile=/dev/null deploy.example.com "connection ${run}" 2>/dev/null
> done
impostor ran: connection 1
impostor ran: connection 2
$ wc -c <known_hosts
0
$ ssh -o UserKnownHostsFile=/dev/null deploy.example.com 'echo release started' 2>stderr.txt; echo "exit status: $?"
exit status: 255
$ grep -o 'Host key verification failed.' stderr.txt
Host key verification failed.
```

## What is not reported

- `StrictHostKeyChecking=yes`, which refuses a host whose key is not
  recorded;
- `StrictHostKeyChecking=accept-new`, which trusts a host on the first
  connection only, records its key, and still rejects a changed key;
- text: `echo 'ssh -o StrictHostKeyChecking=no'`.

```bash file=silent.sh
ssh -o StrictHostKeyChecking=accept-new host true
ssh -o StrictHostKeyChecking=yes host true
echo 'ssh -o StrictHostKeyChecking=no'
```

```console
$ bashq check --rule host-key-verification-disabled silent.sh
✓ No issues (1 file, 0 functions)
```

```console requires=ssh,ssh-keygen,sshd,unshare
$ : >known_hosts; : >impostor.log
$ ssh -o StrictHostKeyChecking=yes deploy.example.com 'echo release started' 2>stderr.txt; echo "exit status: $?"
exit status: 255
$ grep -o 'Host key verification failed.' stderr.txt
Host key verification failed.
$ ssh -o StrictHostKeyChecking=accept-new deploy.example.com first 2>/dev/null; echo "exit status: $?"
impostor ran: first
exit status: 0
$ cut -d' ' -f1,2 known_hosts
deploy.example.com ssh-ed25519
$ new_impostor
$ ssh -o StrictHostKeyChecking=accept-new deploy.example.com second 2>stderr.txt; echo "exit status: $?"
exit status: 255
$ grep -o 'REMOTE HOST IDENTIFICATION HAS CHANGED' stderr.txt
REMOTE HOST IDENTIFICATION HAS CHANGED
$ cat impostor.log
impostor ran: first
```

## Resources

- [OpenSSH: ssh_config(5)](https://man.openbsd.org/ssh_config):
  `StrictHostKeyChecking`, `UserKnownHostsFile`.
- [OpenSSH: ssh-keyscan(1)](https://man.openbsd.org/ssh-keyscan)
