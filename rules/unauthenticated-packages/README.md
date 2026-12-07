[Documentation](../../docs/README.md) › [Rules](../README.md) › `unauthenticated-packages`

# unauthenticated-packages

| Reports | Default |
| --- | --- |
| packages installed without checking their signature | on, error |

## Why is this an issue?

Packages are installed without checking their signature. A package
manager checks that the repository's index is signed by a key it trusts,
and that each package matches the index: that check is what stops a
mirror, a proxy or a network in between from serving any package it
likes. Turned off, the script installs whatever it is given, as root. The
severity is `error`.

### Noncompliant code example

```bash
#!/usr/bin/env bash
set -euo pipefail
# Installs the agent from the vendor's repository.
apt-get update --allow-insecure-repositories
apt-get install -y --allow-unauthenticated agent
```

When the mirror serves a repository that nobody signed, apt takes its
package, although the sources line names the vendor's key in `signed-by`.
Each flag is needed: without `--allow-unauthenticated`, apt reads the
insecure repository but refuses its package (exit status 100).

## How to fix it

Keep the check, and give the repository its key:
`curl -fsSL "$key_url" | gpg --dearmor -o /etc/apt/keyrings/app.gpg`, then
`deb [signed-by=/etc/apt/keyrings/app.gpg] https://… stable main`.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
# Installs the agent from the vendor's repository, signed-by its key.
apt-get update
apt-get install -y agent
```

apt refuses the unsigned repository, takes the one the vendor's key
signed, and refuses a repository signed by another key, or a package
changed after it was signed.

## What bashq reports

| Tool | Reported |
| --- | --- |
| `apt-get`, `apt` | `--allow-unauthenticated`, `--allow-insecure-repositories`, `--force-yes`, `-o Acquire::AllowInsecureRepositories=true`, `-o APT::Get::AllowUnauthenticated=true` |
| `aptitude` | `--allow-untrusted` |
| `yum`, `dnf`, `microdnf` | `--nogpgcheck` |
| `zypper` | `--no-gpg-checks`, `--gpg-auto-import-keys` |
| `rpm` | `--nosignature`, `--nodigest`, `--nogpgcheck` |
| `apk` | `--allow-untrusted` |
| a sources line | `[trusted=yes]` anywhere in the code (`echo 'deb [trusted=yes] …' > …`) |
| `apt-key add`, `apt-key adv` | the key is trusted for every repository of the host, not only the one it signs |

```bash
echo 'deb [trusted=yes] https://x.io stable main' >/etc/apt/sources.list.d/x.list
apt-key add key.gpg
apt-get -o APT::Get::AllowUnauthenticated=true install x
apt-get -o Acquire::AllowInsecureRepositories=true update
apt install --force-yes x
aptitude install --allow-untrusted x
dnf install --nogpgcheck x
microdnf install --nogpgcheck x
zypper --no-gpg-checks install x
zypper --gpg-auto-import-keys install x
rpm -i --nodigest x.rpm
apk add --allow-untrusted x
apt-key adv --recv-keys 0123456789ABCDEF
```

```text
install.sh:1:6 error a [trusted=yes] repository installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:2:1 error apt-key add trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by [unauthenticated-packages]
```

The apt options turn the check off as the flags do, and a `[trusted=yes]`
sources line lets the compliant script take the unsigned package with no
flag at all.

`apt-key add` puts the key in the host's keyring. From then on the key
signs for every repository: another vendor's repository, signed by the
first vendor's key, is taken. Named with its own key in `signed-by`, it is
not.

The proof runs apt only; bashq's report of yum, dnf, zypper, rpm and apk
is checked, not their behaviour.

## What is not reported

Comments, and a sources line with `signed-by`:

```bash
#!/usr/bin/env bash
set -euo pipefail
# yum --nogpgcheck is not used: the key is in the repo file.
echo "deb [signed-by=/etc/apt/keyrings/app.gpg] https://x.io stable main" >/etc/apt/sources.list.d/x.list
yum install -y app
```

## Resources

- [Debian wiki: SecureApt](https://wiki.debian.org/SecureApt)
- [Debian wiki: DebianRepository/UseThirdParty](https://wiki.debian.org/DebianRepository/UseThirdParty):
  keys in `/etc/apt/keyrings`, named with `signed-by`
- [`sources.list(5)`: `signed-by` and `trusted`](https://manpages.debian.org/stable/apt/sources.list.5.en.html)
