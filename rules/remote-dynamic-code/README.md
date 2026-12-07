[Documentation](../../docs/README.md) › [Rules](../README.md) › `remote-dynamic-code`

# remote-dynamic-code

| Reports | Default |
| --- | --- |
| a string built at run time runs on another host or user: ssh host "$cmd" | on |

## Why is this an issue?

A string built at run time runs as code on another host, as another user,
or in a container: the shell over there parses the values again, so a
value with a space, a quote or a `;` changes the command. This is
[`dynamic-code`](../dynamic-code/README.md) across a boundary.

### Noncompliant code example

<!--
The host: every host name reaches an sshd -i of this page, through ssh's
ProxyCommand, that runs the commands with bash on this machine. It runs
as the user; as root, in a user namespace as a user "deploy" of its own
(sshd refuses to run as root without its privilege separation user).

```bash run requires=ssh,ssh-keygen,sshd,unshare
d="${PWD}/ssh"
mkdir -p "${d}/net"
sshd="$(command -v sshd)"
user="$(id -un)"
ssh-keygen -q -t ed25519 -N '' -f "${d}/id"
ssh-keygen -q -t ed25519 -N '' -f "${d}/host_key"
cp "${d}/id.pub" "${d}/authorized_keys"
printf '%s\n' "HostKey ${d}/host_key" 'PidFile none' 'StrictModes no' 'UsePAM no' \
  "AuthorizedKeysFile ${d}/authorized_keys" >"${d}/sshd.conf"
if (( EUID == 0 )); then
  user=deploy
  printf '%s\n' 'root:x:0:0:root:/root:/bin/bash' "deploy:x:4242:4242::${d}:/bin/bash" >"${d}/passwd"
  cat >"${d}/serve.sh" <<SH
exec unshare --user --map-root-user --mount bash -c 'mount --bind "\$0" /etc/passwd && exec unshare --user --map-user=4242 --map-group=4242 ${sshd} -i -f "\$1"' ${d}/passwd "\$1"
SH
else
  printf 'exec %s -i -f "$1"\n' "${sshd}" >"${d}/serve.sh"
fi
printf '%s\n' "Host *" "  User ${user}" "  IdentityFile ${d}/id" '  IdentitiesOnly yes' '  BatchMode yes' \
  "  UserKnownHostsFile ${d}/known_hosts" '  StrictHostKeyChecking accept-new' '  LogLevel ERROR' \
  "  ProxyCommand bash ${d}/serve.sh ${d}/sshd.conf" >"${d}/ssh.conf"
printf '#!/bin/sh\nexec %s -F %s "$@"\n' "$(command -v ssh)" "${d}/ssh.conf" >"${d}/net/ssh"
chmod +x "${d}/net/ssh"
export PATH="${d}/net:${PATH}"
```
-->

```bash file=release.sh
#!/usr/bin/env bash
# Builds a release directory on the build host.
set -euo pipefail

host="build.example.com"

# release <dir>: builds <dir> on the host.
release() {
  local dir="$1"
  echo "building ${dir} on ${host}"
  # The checkout is already there; the build
  # leaves a file named built in it.
  # It needs the toolchain of the host.
  ssh "${host}" "cd ${dir} && touch built"
}

release "$1"
```

bashq reports the `ssh` command. The host builds a plain directory; but a
`;` in the value runs a command of its own on the host, a space splits
the value in two, and a quote breaks the command:

```console requires=ssh,ssh-keygen,sshd,unshare
$ bashq check --rule remote-dynamic-code release.sh
release.sh:14:3 warning ssh runs a string built at run time on the host, whose shell parses the values again: quote them with printf %q, or pass them to a script on the host [remote-dynamic-code]

✗ 1 issue: remote-dynamic-code 1 (1 file, 1 function)
$ mkdir app "my app" "it's"
$ bash release.sh "${PWD}/app"; ls app
building …/app on build.example.com
built
$ bash release.sh "${PWD}/app; touch ${PWD}/injected"; ls injected
building …/app; touch …/injected on build.example.com
injected
$ bash release.sh "${PWD}/my app" 2>/dev/null || echo "failed"; ls "my app"
building …/my app on build.example.com
failed
$ bash release.sh "${PWD}/it's" 2>/dev/null || echo "failed"; ls "it's"
building …/it's on build.example.com
failed
```

## How to fix it

Pass the values as arguments, never inside the code:
`sh -c 'cd "$1" && make' _ "$dir"`. Over ssh, where the command is always a
string, quote each value for the remote shell with `printf %q`, or put the
code in a script on the host and pass it the values.

### Compliant solution

```bash file=release.sh
#!/usr/bin/env bash
# Builds a release directory on the build host.
set -euo pipefail

host="build.example.com"

# release <dir>: builds <dir> on the host.
release() {
  local dir="$1"
  echo "building ${dir} on ${host}"
  # The checkout is already there; the build
  # leaves a file named built in it.
  # It needs the toolchain of the host.
  ssh "${host}" "cd $(printf %q "${dir}") && touch built"
}

release "$1"
```

Each value reaches the host as it is: the directories with a space or a
quote are built, and the one with a `;` does not exist, so nothing runs.

```console requires=ssh,ssh-keygen,sshd,unshare
$ bashq check --rule remote-dynamic-code release.sh
✓ No issues (1 file, 1 function)
$ rm -f injected
$ bash release.sh "${PWD}/my app" >/dev/null; echo "exit status: $?"; ls "my app"
exit status: 0
built
$ bash release.sh "${PWD}/it's" >/dev/null; echo "exit status: $?"; ls "it's"
exit status: 0
built
$ bash release.sh "${PWD}/app; touch ${PWD}/injected" >/dev/null 2>&1; echo "exit status: $?"; ls injected 2>/dev/null || echo "no injected"
exit status: 1
no injected
```

## What bashq reports

- `ssh host "…$x…"`: a remote command with an expansion. ssh's options and
  their values (`-p 2222`, `-i key`, `-o …`, `-l user`) are skipped to find
  the host;
- `su -c "…$x…"`, `su --command="…$x…"`;
- `docker`/`podman exec … sh -c "…$x…"`, `kubectl`/`oc exec … -- bash -c "…$x…"`,
  `xargs sh -c "…$x…"`;
- `find … -exec sh -c '…{}…'`, `xargs -I{} sh -c '…{}…'`: the file name is
  put inside the code, where a name like `a';rm -rf ~;'` runs.

```bash file=forms.sh
ssh -p 2222 -i key -o BatchMode=yes -l app "$host" "rm -rf $dir"
su app -c "deploy $version"
su app --command="deploy $version"
docker exec web sh -c "rm -rf $dir"
kubectl exec web -- bash -c "rm -rf $dir"
printf '%s\n' "$@" | xargs sh -c "gzip $level"
find . -name '*.log' -exec sh -c 'gzip "{}"' \;
printf '%s\n' *.log | xargs -I{} sh -c 'gzip "{}"'
```

```console
$ bashq check --rule remote-dynamic-code forms.sh
forms.sh:1:1 warning ssh runs a string built at run time on the host, whose shell parses the values again: quote them with printf %q, or pass them to a script on the host [remote-dynamic-code]
forms.sh:2:1 warning su -c runs a string built at run time as another user, whose shell parses the values again: pass them as arguments (su -c 'cmd "$1"' user _ "$value") [remote-dynamic-code]
forms.sh:3:1 warning su -c runs a string built at run time as another user, whose shell parses the values again: pass them as arguments (su -c 'cmd "$1"' user _ "$value") [remote-dynamic-code]
forms.sh:4:1 warning docker runs sh -c on a string built at run time: pass the values as arguments (sh -c '…"$1"…' _ "$value") [remote-dynamic-code]
forms.sh:5:1 warning kubectl runs bash -c on a string built at run time: pass the values as arguments (bash -c '…"$1"…' _ "$value") [remote-dynamic-code]
forms.sh:6:22 warning xargs runs sh -c on a string built at run time: pass the values as arguments (sh -c '…"$1"…' _ "$value") [remote-dynamic-code]
forms.sh:7:1 warning find puts each file name inside the code of sh -c, where a name with a quote or a ; runs as code: pass it as an argument (sh -c '…"$1"…' _ {}) [remote-dynamic-code]
forms.sh:8:23 warning xargs puts each file name inside the code of sh -c, where a name with a quote or a ; runs as code: pass it as an argument (sh -c '…"$1"…' _ {}) [remote-dynamic-code]

✗ 8 issues: remote-dynamic-code 8 (1 file, 0 functions)
```

find and xargs put the file name inside the code of `sh -c`, and a file
name runs as a command:

```console
$ mkdir find && cd find && : >'a";touch injected;".log'
$ find . -name '*.log' -exec sh -c 'gzip "{}"' \; 2>/dev/null; ls; cd ..
a";touch injected;".log
injected
$ mkdir xargs && cd xargs && : >'$(touch injected).log'
$ printf '%s\n' *.log | xargs -I{} sh -c 'gzip "{}"' 2>/dev/null; ls; cd ..
$(touch injected).log
injected
```

`su -c`, `docker exec` and `kubectl exec` are not run here: they need root
or a password, a daemon, a cluster. The `sh -c` they run parses its string
the way the `sh -c` of find and xargs does.

## What is not reported

- static code (`su app -c 'deploy --all'`), and a variable host with a
  static command (`ssh "$host" uptime`);
- values passed as arguments (`find … -exec sh -c 'gzip "$1"' _ {} \;`);
- `sudo sh -c "$x"`, which [`dynamic-code`](../dynamic-code/README.md) already
  reports.

```bash file=silent.sh
ssh -p 2222 "$host" uptime
su app -c 'deploy --all'
find . -name '*.log' -exec sh -c 'gzip "$1"' _ {} \;
sh -c 'cd "$1" && make' _ "$dir"
sudo sh -c "$x"
```

```console
$ bashq check --rule remote-dynamic-code silent.sh
✓ No issues (1 file, 0 functions)
$ bashq check --rule dynamic-code silent.sh
silent.sh:5:1 warning sh -c runs a string built at run time as code: pass the values as arguments (sh -c '…$1…' _ "$value") [dynamic-code]

✗ 1 issue: dynamic-code 1 (1 file, 0 functions)
```

The file name passed as an argument is a file name, whatever it holds:

```console
$ mkdir args && cd args && : >'a";touch injected;".log'
$ find . -name '*.log' -exec sh -c 'gzip "$1"' _ {} \;; echo "exit status: $?"; ls; cd ..
exit status: 0
a";touch injected;".log.gz
```

## Resources

- [ShellCheck SC2029](https://www.shellcheck.net/wiki/SC2029): ssh
  expands the command on the client side.
- [Bash manual: `printf`](https://www.gnu.org/software/bash/manual/bash.html#index-printf):
  `%q` quotes the argument so that the shell can read it back.
