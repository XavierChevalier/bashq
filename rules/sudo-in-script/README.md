[Documentation](../../docs/README.md) › [Rules](../README.md) › `sudo-in-script`

# sudo-in-script

| Reports | Default |
| --- | --- |
| sudo in the middle of a script | on |

## Why is this an issue?

The script calls `sudo` along the way. In the middle of a run it asks for a
password: at a terminal the run stops and waits; with none, as in a CI job,
sudo fails at once, after part of the work is done. With credentials still
cached, it runs a command as root without the reader of the script
noticing which parts need it.

### Noncompliant code example

```bash file=setup.sh
#!/usr/bin/env bash
set -euo pipefail
# Sets the build host up.
mkdir -p build
sudo apt-get install -y build-essential
make -C build
```

sudo itself is not run here: run as root, or by a user with `NOPASSWD`, it
asks for nothing. The stand-in in `no-terminal/` does what sudo 1.9.15p5
did when checked by hand, as a user without `NOPASSWD` and with no
terminal (`setsid su nobody -s /bin/bash -c 'sudo true' </dev/null`): it
prints its message and exits with 1.

```bash file=no-terminal/sudo mode=755
#!/bin/sh
echo "sudo: a terminal is required to read the password" >&2
exit 1
```

The script stops at sudo, with `build/` made and `make` not run:

```console
$ bashq check --rule sudo-in-script setup.sh
setup.sh:5:1 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]

✗ 1 issue: sudo-in-script 1 (1 file, 0 functions)
$ PATH="$PWD/no-terminal:$PATH" bash setup.sh </dev/null; echo "exit status: $?"
sudo: a terminal is required to read the password
exit status: 1
$ ls -d build
build
```

## How to fix it

Check for root at the top and re-run the whole script with `sudo` once, or
document in the script's comment which commands need which privilege, and
give the CI user a sudoers rule for exactly those.

### Compliant solution

```bash file=setup.sh
#!/usr/bin/env bash
set -euo pipefail
# Sets the build host up; apt-get needs root, so the whole script runs as root.
[[ ${EUID} -eq 0 ]] || exec sudo "$0" "$@"
mkdir -p build
apt-get install -y build-essential
make -C build
```

```console
$ bashq check --rule sudo-in-script setup.sh
✓ No issues (1 file, 0 functions)
```

The password, if any, is asked once, before any work. `exec sudo "$0" "$@"`
re-runs the whole script, with its arguments, and nothing after it runs
in the first process. The stand-in in `recording/` prints the arguments it
is given, one per line:

```bash file=recording/sudo mode=755
#!/bin/sh
printf 'sudo: [%s]\n' "$@"
```

```bash file=rerun.sh
#!/usr/bin/env bash
exec sudo "$0" "$@"
echo "after the exec"
```

```console
$ PATH="$PWD/recording:$PATH" bash rerun.sh --env prod "two words"; echo "exit status: $?"
sudo: [rerun.sh]
sudo: [--env]
sudo: [prod]
sudo: [two words]
exit status: 0
```

## What bashq reports

A `sudo` command anywhere in the script, in a function, after `exec` or
`command`, or by its path:

```bash file=sudo.sh
f() { sudo systemctl restart app; }
exec sudo apt-get update
command sudo -u app make
/usr/bin/sudo make install
```

```console
$ bashq check --rule sudo-in-script sudo.sh
sudo.sh:1:7 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]
sudo.sh:2:1 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]
sudo.sh:3:1 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]
sudo.sh:4:1 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]

✗ 4 issues: sudo-in-script 4 (1 file, 1 function)
```

## What is not reported

- re-running the whole script as root, the recommended form:
  `[[ $EUID -eq 0 ]] || exec sudo "$0" "$@"`, `sudo -E "${BASH_SOURCE[0]}"`,
  `sudo -u app "$0"`;
- the credential checks a script does up front: `sudo -v`, `sudo -n true`,
  `sudo -k`, `sudo -l`;
- a `sudo` that is an argument of another command (`ssh "$host" sudo
  systemctl restart app`): it runs on the other host, whose sudo rules
  decide.

```bash file=sudo.sh
exec sudo "$0" "$@"
sudo -E "${BASH_SOURCE[0]}"
sudo -u app "$0"
sudo -v
sudo -n true
sudo -k
sudo -l
ssh "$host" sudo systemctl restart app
```

```console
$ bashq check --rule sudo-in-script sudo.sh
✓ No issues (1 file, 0 functions)
```

The local shell does not run a `sudo` given to ssh: it is an argument,
which ssh sends to the other host.

```bash file=recording/ssh mode=755
#!/bin/sh
printf 'ssh: [%s]\n' "$@"
```

```console
$ PATH="$PWD/recording:$PATH" bash -c 'ssh "$1" sudo systemctl restart app' _ build-01
ssh: [build-01]
ssh: [sudo]
ssh: [systemctl]
ssh: [restart]
ssh: [app]
```

## Resources

- [Bash manual: `exec`](https://www.gnu.org/software/bash/manual/bash.html#index-exec)
