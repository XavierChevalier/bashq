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

```bash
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

bashq reports the `ssh` command. ssh sends its command as one string, and
the shell of the host parses `${dir}` again. A plain directory is built;
but a `;` in the value (`app; touch injected`) runs a command of its own on
the host, a space splits the value in two (`cd: too many arguments`), and
a quote leaves the string unterminated: the build fails.

```text
release.sh:14:3 warning ssh runs a string built at run time on the host, whose shell parses the values again: quote them with printf %q, or pass them to a script on the host [remote-dynamic-code]
```

## How to fix it

Pass the values as arguments, never inside the code:
`sh -c 'cd "$1" && make' _ "$dir"`. Over ssh, where the command is always a
string, quote each value for the remote shell with `printf %q`, or put the
code in a script on the host and pass it the values.

### Compliant solution

```bash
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
quote are built, and the one with a `;` does not exist, so `cd` fails and
nothing runs.

## What bashq reports

- `ssh host "…$x…"`: a remote command with an expansion. ssh's options and
  their values (`-p 2222`, `-i key`, `-o …`, `-l user`) are skipped to find
  the host;
- `su -c "…$x…"`, `su --command="…$x…"`;
- `docker`/`podman exec … sh -c "…$x…"`, `kubectl`/`oc exec … -- bash -c "…$x…"`,
  `xargs sh -c "…$x…"`;
- `find … -exec sh -c '…{}…'`, `xargs -I{} sh -c '…{}…'`: the file name is
  put inside the code, where a name like `a';rm -rf ~;'` runs.

```bash
ssh -p 2222 -i key -o BatchMode=yes -l app "$host" "rm -rf $dir"
su app -c "deploy $version"
su app --command="deploy $version"
docker exec web sh -c "rm -rf $dir"
kubectl exec web -- bash -c "rm -rf $dir"
printf '%s\n' "$@" | xargs sh -c "gzip $level"
find . -name '*.log' -exec sh -c 'gzip "{}"' \;
printf '%s\n' *.log | xargs -I{} sh -c 'gzip "{}"'
```

find and xargs put the file name inside the code of `sh -c`, so a file
name runs as a command: `find -exec sh -c 'gzip "{}"'` on a file named
`a";touch injected;".log`, or `xargs -I{}` on one named
`$(touch injected).log`, creates `injected`.

The shell that `su -c`, `docker exec` and `kubectl exec` start parses its
string the same way (the proof does not run them: they need root or a
password, a daemon, a cluster).

## What is not reported

- static code (`su app -c 'deploy --all'`), and a variable host with a
  static command (`ssh "$host" uptime`);
- values passed as arguments (`find … -exec sh -c 'gzip "$1"' _ {} \;`);
- `sudo sh -c "$x"`, which [`dynamic-code`](../dynamic-code/README.md) already
  reports.

```bash
ssh -p 2222 "$host" uptime
su app -c 'deploy --all'
find . -name '*.log' -exec sh -c 'gzip "$1"' _ {} \;
sh -c 'cd "$1" && make' _ "$dir"
sudo sh -c "$x"
```

`sudo sh -c "$x"` is reported by `dynamic-code` instead:

```text
silent.sh:5:1 warning sh -c runs a string built at run time as code: pass the values as arguments (sh -c '…$1…' _ "$value") [dynamic-code]
```

The file name passed as an argument is a file name, whatever it holds:
`find … -exec sh -c 'gzip "$1"' _ {} \;` compresses
`a";touch injected;".log` and runs nothing.

## Resources

- [ShellCheck SC2029](https://www.shellcheck.net/wiki/SC2029): ssh
  expands the command on the client side.
- [Bash manual: `printf`](https://www.gnu.org/software/bash/manual/bash.html#index-printf):
  `%q` quotes the argument so that the shell can read it back.
