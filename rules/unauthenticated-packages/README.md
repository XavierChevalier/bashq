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

<!--
A sandbox for apt: its configuration, state and cache are in apt/, it
reads local file: repositories, as the current user, and downloads only,
with no dpkg to call: nothing is installed. The functions make a
repository holding the package agent 1.0 (repo), a signing key (key), the
signed Release of a repository (sign), and the one sources line of the
sandbox, with a fresh state (sources).

```bash run requires=apt-get,dpkg-deb,gpg
W="$PWD/apt"
mkdir -p "$W"/etc/{sources.list.d,trusted.gpg.d,apt.conf.d,preferences.d}
: >"$W/apt.status"
cat >"$W/apt.conf" <<CONF
Dir::Etc "$W/etc";
Dir::State "$W/state";
Dir::State::status "$W/apt.status";
Dir::Cache "$W/cache";
Dir::Bin::dpkg "/bin/false";
Debug::NoLocking "true";
APT::Sandbox::User "$(id -un)";
APT::Get::Download-Only "true";
CONF
export APT_CONFIG="$W/apt.conf" GNUPGHOME="$PWD/gnupg"
mkdir -m 700 "$GNUPGHOME"
repo() {
  local pkg="build/agent" deb="$1/agent_1.0_all.deb"
  mkdir -p "$pkg/DEBIAN" "$1"
  printf 'Package: agent\nVersion: 1.0\nArchitecture: all\nMaintainer: doc <doc@example.com>\nDescription: doc\n' >"$pkg/DEBIAN/control"
  dpkg-deb --root-owner-group -b "$pkg" "$deb" >/dev/null
  {
    printf 'Package: agent\nVersion: 1.0\nArchitecture: all\nMaintainer: doc <doc@example.com>\n'
    printf 'Filename: ./%s\nSize: %s\nSHA256: %s\nDescription: doc\n' \
      "${deb##*/}" "$(stat -c %s "$deb")" "$(sha256sum <"$deb" | cut -d' ' -f1)"
  } >"$1/Packages"
}
key() {
  gpg --batch --passphrase '' --quick-gen-key "$1 <$1@example.com>" ed25519 sign never 2>/dev/null
  gpg --export "$1@example.com" >"$1.gpg"
}
sign() {
  {
    echo "Date: $(date -Ru)"
    echo "SHA256:"
    printf ' %s %s Packages\n' "$(sha256sum <"$1/Packages" | cut -d' ' -f1)" "$(stat -c %s "$1/Packages")"
  } >"$1/Release"
  gpg --batch --yes -u "$2@example.com" --clearsign -o "$1/InRelease" "$1/Release" 2>/dev/null
}
sources() {
  rm -rf "$W/state" "$W/cache"
  mkdir -p "$W/state/lists/partial" "$W/cache/archives/partial"
  printf '%s\n' "$1" >"$W/etc/sources.list"
}
key vendor
key attacker
repo "$PWD/mirror"
```
-->

The vendor's key is `vendor.gpg`. The mirror serves a repository that
nobody signed:

```bash file=provision.sh
#!/usr/bin/env bash
set -euo pipefail
# Installs the agent from the vendor's repository.
apt-get update --allow-insecure-repositories
apt-get install -y --allow-unauthenticated agent
```

The outputs of apt are sent to `/dev/null`, as their wording changes from
one apt to the next: the exit status says whether apt took the package
(0) or refused it (100).

```console requires=apt-get,dpkg-deb,gpg
$ bashq check --rule unauthenticated-packages provision.sh
provision.sh:4:1 error apt-get --allow-insecure-repositories installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
provision.sh:5:1 error apt-get --allow-unauthenticated installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]

✗ 2 issues: unauthenticated-packages 2 (1 file, 0 functions)
$ sources "deb [signed-by=$PWD/vendor.gpg] file:$PWD/mirror ./"
$ bash provision.sh >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
```

apt took the unsigned package, although the sources line names the
vendor's key. Each flag is needed: without `--allow-unauthenticated`, apt
reads the insecure repository but refuses its package.

```console requires=apt-get,dpkg-deb,gpg
$ sources "deb [signed-by=$PWD/vendor.gpg] file:$PWD/mirror ./"
$ apt-get update --allow-insecure-repositories >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ apt-get install -y agent >/dev/null 2>&1; echo "exit status: $?"
exit status: 100
```

## How to fix it

Keep the check, and give the repository its key:
`curl -fsSL "$key_url" | gpg --dearmor -o /etc/apt/keyrings/app.gpg`, then
`deb [signed-by=/etc/apt/keyrings/app.gpg] https://… stable main`.

### Compliant solution

```bash file=provision.sh
#!/usr/bin/env bash
set -euo pipefail
# Installs the agent from the vendor's repository, signed-by its key.
apt-get update
apt-get install -y agent
```

apt refuses the unsigned repository, takes the one the vendor's key
signed, and refuses a repository signed by another key, or a package
changed after it was signed:

```console requires=apt-get,dpkg-deb,gpg
$ bashq check --rule unauthenticated-packages provision.sh
✓ No issues (1 file, 0 functions)
$ sources "deb [signed-by=$PWD/vendor.gpg] file:$PWD/mirror ./"
$ bash provision.sh >/dev/null 2>&1; echo "unsigned: exit status $?"
unsigned: exit status 100
$ repo "$PWD/vendor" && sign "$PWD/vendor" vendor
$ sources "deb [signed-by=$PWD/vendor.gpg] file:$PWD/vendor ./"
$ bash provision.sh >/dev/null 2>&1; echo "signed by the vendor: exit status $?"
signed by the vendor: exit status 0
$ repo "$PWD/forged" && sign "$PWD/forged" attacker
$ sources "deb [signed-by=$PWD/vendor.gpg] file:$PWD/forged ./"
$ bash provision.sh >/dev/null 2>&1; echo "signed by another key: exit status $?"
signed by another key: exit status 100
$ echo "tampered" >>vendor/agent_1.0_all.deb
$ sources "deb [signed-by=$PWD/vendor.gpg] file:$PWD/vendor ./"
$ bash provision.sh >/dev/null 2>&1; echo "package changed: exit status $?"
package changed: exit status 100
```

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

```bash file=install.sh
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

```console
$ bashq check --rule unauthenticated-packages install.sh
install.sh:1:6 error a [trusted=yes] repository installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:2:1 error apt-key add trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by [unauthenticated-packages]
install.sh:3:1 error apt-get -o APT::Get::AllowUnauthenticated=true installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:4:1 error apt-get -o Acquire::AllowInsecureRepositories=true installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:5:1 error apt --force-yes installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:6:1 error aptitude --allow-untrusted installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:7:1 error dnf --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:8:1 error microdnf --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:9:1 error zypper --no-gpg-checks installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:10:1 error zypper --gpg-auto-import-keys installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:11:1 error rpm --nodigest installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:12:1 error apk --allow-untrusted installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
install.sh:13:1 error apt-key adv trusts the key for every repository of the host: put it in /etc/apt/keyrings and name it with signed-by [unauthenticated-packages]

✗ 13 issues: unauthenticated-packages 13 (1 file, 0 functions)
```

The apt options turn the check off as the flags do, and a `[trusted=yes]`
sources line lets the compliant script take the unsigned package with no
flag at all:

```console requires=apt-get,dpkg-deb,gpg
$ sources "deb file:$PWD/mirror ./"
$ apt-get -o Acquire::AllowInsecureRepositories=true update >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ apt-get -o APT::Get::AllowUnauthenticated=true install -y agent >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ sources "deb [trusted=yes] file:$PWD/mirror ./"
$ bash provision.sh >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
```

`apt-key add` puts the key in the host's keyring, as `trusted.gpg.d/`
holds it here (apt-key itself may need root, and is not run). From then
on the key signs for every repository: another vendor's repository,
signed by the first vendor's key, is taken. Named with its own key in
`signed-by`, it is not.

```console requires=apt-get,dpkg-deb,gpg
$ key other && cp vendor.gpg apt/etc/trusted.gpg.d/vendor.gpg
$ repo "$PWD/other" && sign "$PWD/other" vendor
$ sources "deb file:$PWD/other ./"
$ bash provision.sh >/dev/null 2>&1; echo "exit status: $?"
exit status: 0
$ sources "deb [signed-by=$PWD/other.gpg] file:$PWD/other ./"
$ bash provision.sh >/dev/null 2>&1; echo "exit status: $?"
exit status: 100
```

yum, dnf, zypper, rpm and apk are not run here: bashq's report of them is
shown, not their behaviour.

## What is not reported

Comments, and a sources line with `signed-by`:

```bash file=provision.sh
#!/usr/bin/env bash
set -euo pipefail
# yum --nogpgcheck is not used: the key is in the repo file.
echo "deb [signed-by=/etc/apt/keyrings/app.gpg] https://x.io stable main" >/etc/apt/sources.list.d/x.list
yum install -y app
```

```console
$ bashq check --rule unauthenticated-packages provision.sh
✓ No issues (1 file, 0 functions)
```

<!--
```bash run requires=gpg
gpgconf --kill gpg-agent
```
-->

## Resources

- [Debian wiki: SecureApt](https://wiki.debian.org/SecureApt)
- [Debian wiki: DebianRepository/UseThirdParty](https://wiki.debian.org/DebianRepository/UseThirdParty):
  keys in `/etc/apt/keyrings`, named with `signed-by`
- [`sources.list(5)`: `signed-by` and `trusted`](https://manpages.debian.org/stable/apt/sources.list.5.en.html)
