[Documentation](../../docs/README.md) › [Rules](../README.md) › `interactive-command`

# interactive-command

| Reports | Default |
| --- | --- |
| a command waits for an answer or a terminal: apt-get without -y, docker -it | on |

## Why is this an issue?

A command asks a question, opens an editor or needs a terminal. In CI,
cron, a Dockerfile or over ssh there is no terminal and nobody to answer:
the command waits until the job times out, or gives up at once. `apt-get`
reads no answer and aborts, `docker run -it` refuses to start, `git commit`
finds no editor.

### Noncompliant code example

<!--
Stand-ins, without root and offline. apt-get reads, through APT_CONFIG, a
repository of this directory where curl depends on libcurl4; no package
file exists, so nothing can be downloaded nor installed. docker talks to a
stand-in of its API on 127.0.0.1 that answers {} and logs each request to
api.log.

```bash run requires=apt-get
unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy ALL_PROXY all_proxy
d="$PWD/apt"
mkdir -p "$d/repo" "$d/etc/apt/apt.conf.d" "$d/etc/apt/preferences.d" \
  "$d/etc/apt/sources.list.d" "$d/var/lib/dpkg" "$d/var/lib/apt/lists/partial" \
  "$d/var/cache/apt/archives/partial"
: >"$d/var/lib/dpkg/status"
printf '%s\n' "Package: curl" "Version: 1.0" "Architecture: all" "Depends: libcurl4" \
  "Filename: ./curl_1.0_all.deb" "Size: 100" "Description: c" "" \
  "Package: libcurl4" "Version: 1.0" "Architecture: all" \
  "Filename: ./libcurl4_1.0_all.deb" "Size: 100" "Description: l" "" >"$d/repo/Packages"
echo "deb [trusted=yes] file:$d/repo ./" >"$d/etc/apt/sources.list"
printf '%s\n' "Dir \"$d/\";" "Dir::State::status \"$d/var/lib/dpkg/status\";" \
  'Debug::NoLocking "true";' "APT::Sandbox::User \"$(id -un)\";" >"$d/apt.conf"
export APT_CONFIG="$d/apt.conf"
apt-get update >/dev/null 2>&1
```

```bash run requires=docker,python3
unset DOCKER_HTTPS_PROXY DOCKER_CONFIG DOCKER_CONTEXT
cat >api.py <<'PY'
import http.server, os
class H(http.server.BaseHTTPRequestHandler):
    def r(self):
        with open("api.log", "a") as f:
            f.write(self.command + " " + self.path + "\n")
        self.send_response(200)
        self.send_header("Api-Version", "1.43")
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(b"{}")
    do_GET = do_POST = do_HEAD = r
    def log_message(self, *a): pass
s = http.server.HTTPServer(("127.0.0.1", 0), H)
open("port.tmp", "w").write(str(s.server_address[1]))
os.rename("port.tmp", "port")
s.serve_forever()
PY
python3 api.py >/dev/null 2>&1 &
for _ in $(seq 50); do [[ -f port ]] && break; sleep 0.1; done
export DOCKER_HOST="tcp://127.0.0.1:$(<port)"
: >api.log
```
-->

```bash file=setup.sh
#!/usr/bin/env bash
apt-get install curl
docker exec -it db psql -U app -c 'select 1'
```

```console
$ bashq check --rule interactive-command setup.sh
setup.sh:2:1 warning apt-get install asks for confirmation: with no terminal the script hangs or fails; add -y [interactive-command]
setup.sh:3:1 warning docker exec -it needs a terminal: with no terminal, or with input from a pipe, it fails at once; drop -t [interactive-command]

✗ 2 issues: interactive-command 2 (1 file, 0 functions)
```

`apt-get install curl` must also install `libcurl4`: it asks, reads no
answer, and aborts with status 1. Neither `</dev/null` nor
`DEBIAN_FRONTEND=noninteractive` answers it:

```console requires=apt-get
$ apt-get install curl >apt.out 2>&1; echo "exit status: $?"; grep 'Abort\.' apt.out
exit status: 1
…ontinue? [Y/n] Abort.
$ apt-get install curl </dev/null >apt.out 2>&1; echo "exit status: $?"; grep 'Abort\.' apt.out
exit status: 1
…ontinue? [Y/n] Abort.
$ DEBIAN_FRONTEND=noninteractive apt-get install curl >apt.out 2>&1; echo "exit status: $?"; grep 'Abort\.' apt.out
exit status: 1
…ontinue? [Y/n] Abort.
```

apt asks only when it does more than it was told. `libcurl4` alone has no
dependency: apt goes straight to the download (which fails here, status
100, as no package file exists), so the same line passes on one image and
hangs on the next:

```console requires=apt-get
$ apt-get install libcurl4 >apt.out 2>&1; echo "exit status: $?"; grep -c 'Abort\.' apt.out
exit status: 100
0
```

`docker exec -it` with no terminal refuses to start: it never asks the
daemon to run the command.

```console requires=docker,python3
$ docker exec -it db psql -U app -c 'select 1' 2>/dev/null; echo "exit status: $?"; grep -c 'POST .*/exec' api.log
exit status: 1
0
```

## How to fix it

Answer on the command line: `apt-get install -y`,
`dnf install -y`, `zypper --non-interactive install`,
`pacman -S --noconfirm`, `terraform apply -auto-approve` (or apply a saved
plan), `git commit -m`, `git commit --amend --no-edit`, `git tag -a -m`,
`GIT_SEQUENCE_EDITOR=: git rebase -i`. Drop `-t` from `docker run -it`, and
`-i` too when the command reads no input.

### Compliant solution

```bash file=setup.sh
#!/usr/bin/env bash
apt-get install -y curl
docker exec db psql -U app -c 'select 1'
```

```console
$ bashq check --rule interactive-command setup.sh
✓ No issues (1 file, 0 functions)
```

apt-get goes past the question to the download (status 100: the stand-in
has no package file), and docker asks the daemon to run the command:

```console requires=apt-get
$ apt-get install -y curl >apt.out 2>&1; echo "exit status: $?"; grep -c 'Abort\.' apt.out
exit status: 100
0
```

```console requires=docker,python3
$ : >api.log; docker exec db psql -U app -c 'select 1' >/dev/null 2>&1; grep -c 'POST .*/exec' api.log
1
```

## What bashq reports

One finding per command:

| Command | Waits for | Does not wait with |
| --- | --- | --- |
| `apt-get`, `apt` `install`, `remove`, `purge`, `upgrade`, `dist-upgrade`, `full-upgrade`, `autoremove`, `build-dep`… | "Do you want to continue?" | `-y`, `--yes`, `--assume-yes`, `-qq` (or `-q -q`, `-q=2`), `-s` and the other no-action options |
| `yum`, `dnf`, `microdnf` `install`, `remove`, `erase`, `update`, `upgrade`, `downgrade`, `reinstall`, `autoremove`… | "Is this ok [y/N]" | `-y`, `--assumeyes` |
| `zypper` `install`, `remove`, `update`, `dist-upgrade`, `patch` (`in`, `rm`…) | "Continue?" | `-n`, `--non-interactive` before the subcommand; `-y`, `--no-confirm` after it |
| `pacman -S`, `-R`, `-U` | "Proceed with installation?" | `--noconfirm`; `-S` that only refreshes (`-Sy`) or searches (`-Ss`, `-Si`) |
| `terraform`, `tofu` `apply`, `destroy` | "Enter a value:" | `-auto-approve`, or a saved plan: `terraform apply tfplan` |
| `git commit` | an editor for the message | `-m`, `-F`, `-C`, `--fixup=<commit>`, `--no-edit` |
| `git tag -a`, `-s`, `-u` | an editor for the message | `-m`, `-F` |
| `git rebase -i` | an editor for the todo list | `GIT_SEQUENCE_EDITOR` |
| `docker run`, `docker exec` with `-i` and `-t` (`-it`, `--interactive --tty`) | a terminal on its input | `-d`; `-t` or `-i` alone |

The questions of yum, dnf, zypper, pacman and terraform are those of their
documentation; apt-get, docker and git are run on this page.

Each option of the apt-get row goes past the question (status 100: the
download fails), `-s` only simulates, and a pipe answers it:

```console requires=apt-get
$ for opt in -y --yes --assume-yes -qq '-q -q' -q=2; do
>   apt-get install $opt curl >apt.out 2>&1
>   echo "$opt: exit status $?, $(grep -c 'Abort\.' apt.out) abort"
> done
-y: exit status 100, 0 abort
--yes: exit status 100, 0 abort
--assume-yes: exit status 100, 0 abort
-qq: exit status 100, 0 abort
-q -q: exit status 100, 0 abort
-q=2: exit status 100, 0 abort
$ apt-get install -s curl >apt.out 2>&1; echo "exit status: $?"; grep '^Inst curl' apt.out
exit status: 0
Inst curl (1.0 localhost [all])
$ yes | apt-get install curl >apt.out 2>&1; echo "exit status: $?"; grep -c 'Abort\.' apt.out
exit status: 100
0
```

docker starts with `-t` or `-i` alone, and refuses `-it` with its input
from a file:

```console requires=docker,python3
$ : >api.log; docker exec -i db true >/dev/null 2>&1; grep -c 'POST .*/exec' api.log
1
$ : >api.log; docker exec -t db true >/dev/null 2>&1; grep -c 'POST .*/exec' api.log
1
$ echo 'select 1;' >dump.sql
$ : >api.log; docker run -it postgres psql <dump.sql 2>/dev/null; echo "exit status: $?"; grep -c 'POST' api.log
exit status: 1
0
```

<!--
git: a repository with one commit, git's own configuration only, and an
editor that records that it ran (it writes a message, and leaves a rebase's
todo list as it is).

```bash run requires=git
unset "${!GIT_@}" VISUAL EDITOR
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
export GIT_AUTHOR_NAME=a GIT_AUTHOR_EMAIL=a@example.com
export GIT_COMMITTER_NAME=a GIT_COMMITTER_EMAIL=a@example.com
cat >editor <<SH
#!/bin/sh
echo "editor ran on \${1##*/}" >>"$PWD/editor.log"
case "\$1" in *-todo) ;; *) echo message >"\$1" ;; esac
SH
chmod +x editor
git init -q -b main repo
(cd repo && echo 1 >file && git add file && git commit -q -m first)
```
-->

`git commit` with no terminal (`TERM=dumb` here) and no editor set fails;
with a terminal, it runs the editor and waits for it, as `git tag -a` and
`git rebase -i` do; `-m`, `--no-edit` and `GIT_SEQUENCE_EDITOR` open none:

```console requires=git
$ cd repo && echo 2 >file
$ git commit -a 2>&1 | grep -o 'EDITOR unset'; git rev-list --count HEAD
EDITOR unset
1
$ TERM=xterm EDITOR=../editor git commit -q -a; TERM=xterm EDITOR=../editor git tag -a v1
$ TERM=xterm EDITOR=../editor git rebase -q -i HEAD~1 >/dev/null 2>&1; cat ../editor.log
editor ran on COMMIT_EDITMSG
editor ran on TAG_EDITMSG
editor ran on git-rebase-todo
$ rm ../editor.log; echo 3 >file
$ TERM=xterm EDITOR=../editor git commit -q -a -m third
$ TERM=xterm EDITOR=../editor git commit -q --amend --no-edit
$ TERM=xterm EDITOR=../editor git tag -a v2 -m two
$ TERM=xterm EDITOR=../editor GIT_SEQUENCE_EDITOR=: git rebase -q -i HEAD~1 >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ ls ../editor.log 2>/dev/null || echo "no editor ran"
no editor ran
$ cd ..
```

## What is not reported

`DEBIAN_FRONTEND=noninteractive` does not answer apt: it is for debconf's
questions, not apt's. Neither does `< /dev/null`: apt reads no answer and
aborts (both shown above). Not reported:

- input piped in or read from a file: `yes | apt-get install …`,
  `echo yes | terraform apply`, a function called with `yes | install`;
- an argument that may hold options bashq cannot see: `"$@"`,
  `"${opts[@]}"`, `$APT_OPTS`, `$(…)`. Options assigned in the file
  (`APT_OPTS='-y'`) are read;
- a file that answers some other way: `Assume-Yes` or `APT_CONFIG` for
  apt, `assumeyes` for dnf, `TF_CLI_ARGS`, an editor set with `GIT_EDITOR`,
  `GIT_SEQUENCE_EDITOR`, `EDITOR`, `VISUAL` or `core.editor`;
- a script written for a person: it reads its input itself (`read`,
  `select`) or tests for a terminal (`[ -t 0 ]`, `tty`); and a command
  that runs only after a test for a terminal, for `CI` or for a variable
  like `INTERACTIVE` or `ASSUME_YES`: `[[ -t 0 ]] && docker exec -it app make`;
- `docker -it` that runs the image's command, a shell, a REPL, a database
  client or an editor, for a person: `docker exec -it app bash`,
  `docker exec -it db psql`, `rails console`. With `sh -c`, `psql -c`, a
  script or any other program it is reported; and always when its input
  comes from a pipe or a file, where docker refuses to start:
  `docker exec -it db psql < dump.sql`;
- a function of the file or a bashx `mock` with the command's name, and
  the same words in a string or a heredoc;
- `ssh-keygen` without `-N`: with its input closed, as in CI, it takes an
  empty passphrase without waiting, and in a script for a person the
  question is wanted. `podman -it` only warns. `git merge` opens no editor
  without a terminal.

```bash file=quiet.sh
#!/usr/bin/env bash
yes | apt-get install curl
docker exec -it app bash
ssh-keygen -t ed25519 -f key
git merge --no-ff side
GIT_SEQUENCE_EDITOR=: git rebase -i HEAD~1
```

```bash file=loud.sh
#!/usr/bin/env bash
DEBIAN_FRONTEND=noninteractive apt-get install curl
apt-get install curl </dev/null
docker run -it postgres psql <dump.sql
git commit -a
git tag -a v1
git rebase -i HEAD~1
```

```console
$ bashq check --rule interactive-command quiet.sh
✓ No issues (1 file, 0 functions)
$ bashq check --rule interactive-command loud.sh
loud.sh:2:1 warning apt-get install asks for confirmation: with no terminal the script hangs or fails; add -y [interactive-command]
loud.sh:3:1 warning apt-get install asks for confirmation: with no terminal the script hangs or fails; add -y [interactive-command]
loud.sh:4:1 warning docker run -it needs a terminal: with no terminal, or with input from a pipe, it fails at once; drop -t [interactive-command]
loud.sh:5:1 warning git commit opens an editor for the message: with no terminal the script hangs or fails; add -m or -F [interactive-command]
loud.sh:6:1 warning git tag -a opens an editor for the message: with no terminal the script hangs or fails; add -m or -F [interactive-command]
loud.sh:7:1 warning git rebase -i opens an editor for the todo list: with no terminal the script hangs or fails; set GIT_SEQUENCE_EDITOR=: to keep the list as it is [interactive-command]

✗ 6 issues: interactive-command 6 (1 file, 0 functions)
```

`ssh-keygen` with its input closed (the runner's input is `/dev/null`)
writes a key with no passphrase, without waiting:

```console requires=ssh-keygen
$ env -u SSH_ASKPASS -u DISPLAY ssh-keygen -q -t ed25519 -f key >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ ssh-keygen -y -P '' -f key | cut -d' ' -f1
ssh-ed25519
```

`git merge` with an editor set opens none when the merge needs no
resolving:

```console requires=git
$ cd repo && git checkout -q -b side && echo side >other && git add other && git commit -q -m side
$ git checkout -q main && echo 4 >file && git commit -q -a -m fourth
$ TERM=xterm EDITOR=../editor git merge -q --no-ff side; echo "exit status: $?"; git log -1 --format=%s
exit status: 0
Merge branch 'side'
$ ls ../editor.log 2>/dev/null || echo "no editor ran"
no editor ran
$ cd ..
```

Settings outside the script (`/etc/apt/apt.conf.d`, `~/.gitconfig`, a
`TF_CLI_ARGS` set by the CI) cannot be seen from it: bashq asks for the
option on the command line, where every run gets it.

## Resources

- [apt-get(8)](https://manpages.debian.org/stable/apt/apt-get.8.en.html): `-y`, `--assume-yes`
- [Terraform: `apply`, `-auto-approve`](https://developer.hashicorp.com/terraform/cli/commands/apply)
- [Git: `git commit`](https://git-scm.com/docs/git-commit)
- [Docker: `docker container exec`](https://docs.docker.com/reference/cli/docker/container/exec/)
