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

```bash
#!/usr/bin/env bash
set -euo pipefail
# Sets the build host up.
mkdir -p build
sudo apt-get install -y build-essential
make -C build
```

Run by a user without `NOPASSWD` and with no terminal, as in CI, sudo
prints `sudo: a terminal is required to read the password` and exits with
1 (sudo 1.9.15p5, checked by hand with
`setsid su nobody -s /bin/bash -c 'sudo true' </dev/null`). The script
then stops at sudo, with `build/` made and `make` not run.

## How to fix it

Check for root at the top and re-run the whole script with `sudo` once, or
document in the script's comment which commands need which privilege, and
give the CI user a sudoers rule for exactly those.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
# Sets the build host up; apt-get needs root, so the whole script runs as root.
[[ ${EUID} -eq 0 ]] || exec sudo "$0" "$@"
mkdir -p build
apt-get install -y build-essential
make -C build
```

The password, if any, is asked once, before any work. `exec sudo "$0" "$@"`
re-runs the whole script, with its arguments, each kept whole
(`"two words"` stays one argument), and nothing after it runs in the first
process.

## What bashq reports

A `sudo` command anywhere in the script, in a function, after `exec` or
`command`, or by its path:

```bash
f() { sudo systemctl restart app; }
exec sudo apt-get update
command sudo -u app make
/usr/bin/sudo make install
```

```text
sudo.sh:1:7 warning sudo in the middle of the script asks for a password or runs as root unnoticed: run the whole script as root (exec sudo "$0" "$@" at the top), or say which privilege it needs [sudo-in-script]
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

```bash
exec sudo "$0" "$@"
sudo -E "${BASH_SOURCE[0]}"
sudo -u app "$0"
sudo -v
sudo -n true
sudo -k
sudo -l
ssh "$host" sudo systemctl restart app
```

The local shell does not run a `sudo` given to ssh: it is an argument,
which ssh sends to the other host.

## Resources

- [Bash manual: `exec`](https://www.gnu.org/software/bash/manual/bash.html#index-exec)
