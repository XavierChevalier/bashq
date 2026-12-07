[Documentation](../../docs/README.md) › [Rules](../README.md) › `unpinned-dependency`

# unpinned-dependency

| Reports | Default |
| --- | --- |
| a package installed without a version | on |

## Why is this an issue?

A package is installed without a version: the package manager takes the
newest the repository holds. The same script installs different code from
one run to the next, a build that passed yesterday breaks today, and a
compromised release gets in unnoticed.

### Noncompliant code example

<!--
A sandbox for apt: its configuration, state and cache are in apt/, it
reads the local repository repo/, as the current user, and downloads
only, with no dpkg to call: nothing is installed. The repository is
[trusted=yes], to keep the example on versions. publish adds a release of
a package to it.

```bash run requires=apt-get,dpkg-deb
W="$PWD/apt"
mkdir -p "$W"/etc/{sources.list.d,trusted.gpg.d,apt.conf.d,preferences.d} \
  "$W"/state/lists/partial "$W"/cache/archives/partial repo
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
export APT_CONFIG="$W/apt.conf"
echo "deb [trusted=yes] file:$PWD/repo ./" >"$W/etc/sources.list"
publish() {
  local pkg="build/$1-$2" deb="repo/$1_$2_all.deb"
  mkdir -p "$pkg/DEBIAN"
  printf 'Package: %s\nVersion: %s\nArchitecture: all\nMaintainer: doc <doc@example.com>\nDescription: doc\n' \
    "$1" "$2" >"$pkg/DEBIAN/control"
  dpkg-deb --root-owner-group -b "$pkg" "$deb" >/dev/null
  {
    printf 'Package: %s\nVersion: %s\nArchitecture: all\nMaintainer: doc <doc@example.com>\n' "$1" "$2"
    printf 'Filename: ./%s\nSize: %s\nSHA256: %s\nDescription: doc\n\n' \
      "${deb##*/}" "$(stat -c %s "$deb")" "$(sha256sum <"$deb" | cut -d' ' -f1)"
  } >>repo/Packages
}
publish curl 1.0
publish git 1.0
```
-->

The repository holds curl 1.0 and git 1.0:

```bash file=build-image.sh
#!/usr/bin/env bash
set -euo pipefail
# Builds the image.
apt-get update
apt-get install -y curl git
```

apt prints the package and the version of each download on its `Get:`
lines. Once the repository publishes curl 2.0, the same script installs
it:

```console requires=apt-get,dpkg-deb
$ bashq check --rule unpinned-dependency build-image.sh
build-image.sh:5:1 warning apt-get installs curl, git without a version: pin it (curl=<version>), so that every run installs the same code [unpinned-dependency]

✗ 1 issue: unpinned-dependency 1 (1 file, 0 functions)
$ bash build-image.sh 2>&1 | grep -oE ' (curl|git) [0-9.]+ ' | cut -d' ' -f2,3
curl 1.0
git 1.0
$ publish curl 2.0
$ bash build-image.sh 2>&1 | grep -oE ' (curl|git) [0-9.]+ ' | cut -d' ' -f2,3
curl 2.0
git 1.0
```

## How to fix it

Pin the versions in the script, or move them to a lockfile or a
requirements file the script installs from, and update them on purpose.

### Compliant solution

```bash file=build-image.sh
#!/usr/bin/env bash
set -euo pipefail
# Builds the image.
apt-get update
apt-get install -y curl=1.0 git=1.0
```

The repository holds curl 1.0 and 2.0, then 3.0: the script installs
curl 1.0 on every run.

```console requires=apt-get,dpkg-deb
$ bashq check --rule unpinned-dependency build-image.sh
✓ No issues (1 file, 0 functions)
$ bash build-image.sh 2>&1 | grep -oE ' (curl|git) [0-9.]+ ' | cut -d' ' -f2,3
curl 1.0
git 1.0
$ publish curl 3.0
$ bash build-image.sh 2>&1 | grep -oE ' (curl|git) [0-9.]+ ' | cut -d' ' -f2,3
curl 1.0
git 1.0
```

## What bashq reports

| Tool | Installs | Pinned |
| --- | --- | --- |
| `apt-get install`, `apt install` | packages | `curl=7.88.1-10` |
| `yum`, `dnf`, `microdnf install` | packages | `nginx-1.20.1` |
| `apk add` | packages | `curl=8.5.0-r0`, `curl~8.5` |
| `pip install`, `pip3`, `python -m pip` | packages | `requests==2.31.0`, `~=`, a URL with `@`, a wheel or an archive |
| `npm install`, `npm i`, `npm add`, `yarn add`, `yarn global add`, `pnpm add` | packages | `typescript@5.4.5`, `@scope/pkg@1.2.3` |
| `gem install` | gems | `-v 2.5.6`, `bundler:2.5.6` |
| `go install` | modules | `gopls@v0.15.3`; `@latest` is not a version |
| `cargo install` | crates | `--version 14.1.0`, `ripgrep@14.1.0` |

```bash file=install.sh
apt install curl
dnf install -y nginx
microdnf install nginx
yum install nginx
apk add curl
pip install requests
pip3 install requests
python3 -m pip install requests
npm install -g typescript
npm i typescript
yarn add typescript
yarn global add typescript
pnpm add typescript
gem install bundler
go install golang.org/x/tools/gopls@latest
cargo install ripgrep
```

```console
$ bashq check --rule unpinned-dependency install.sh
install.sh:1:1 warning apt installs curl without a version: pin it (curl=<version>), so that every run installs the same code [unpinned-dependency]
install.sh:2:1 warning dnf installs nginx without a version: pin it (nginx-<version>), so that every run installs the same code [unpinned-dependency]
install.sh:3:1 warning microdnf installs nginx without a version: pin it (nginx-<version>), so that every run installs the same code [unpinned-dependency]
install.sh:4:1 warning yum installs nginx without a version: pin it (nginx-<version>), so that every run installs the same code [unpinned-dependency]
install.sh:5:1 warning apk installs curl without a version: pin it (curl=<version>), so that every run installs the same code [unpinned-dependency]
install.sh:6:1 warning pip installs requests without a version: pin it (requests==<version>), so that every run installs the same code [unpinned-dependency]
install.sh:7:1 warning pip3 installs requests without a version: pin it (requests==<version>), so that every run installs the same code [unpinned-dependency]
install.sh:8:1 warning pip installs requests without a version: pin it (requests==<version>), so that every run installs the same code [unpinned-dependency]
install.sh:9:1 warning npm installs typescript without a version: pin it (typescript@<version>), so that every run installs the same code [unpinned-dependency]
install.sh:10:1 warning npm installs typescript without a version: pin it (typescript@<version>), so that every run installs the same code [unpinned-dependency]
install.sh:11:1 warning yarn installs typescript without a version: pin it (typescript@<version>), so that every run installs the same code [unpinned-dependency]
install.sh:12:1 warning yarn installs typescript without a version: pin it (typescript@<version>), so that every run installs the same code [unpinned-dependency]
install.sh:13:1 warning pnpm installs typescript without a version: pin it (typescript@<version>), so that every run installs the same code [unpinned-dependency]
install.sh:14:1 warning gem installs bundler without a version: pin it (-v <version>), so that every run installs the same code [unpinned-dependency]
install.sh:15:1 warning go installs golang.org/x/tools/gopls@latest without a version: pin it (golang.org/x/tools/gopls@<version>), so that every run installs the same code [unpinned-dependency]
install.sh:16:1 warning cargo installs ripgrep without a version: pin it (--version <version>), so that every run installs the same code [unpinned-dependency]

✗ 16 issues: unpinned-dependency 16 (1 file, 0 functions)
```

The other package managers are not run here: bashq's report of them is
shown, not their behaviour.

## What is not reported

Pinned packages; installs from a lockfile or a requirements file
(`npm ci`, `npm install`, `yarn install`, `pip install -r
requirements.txt`); local packages (`./tool.deb`, `pip install .`,
`pip install -e .`, `go install ./cmd/x`, `cargo install --path .`); a
package list from a variable (`"${pkgs[@]}"`); and other subcommands
(`apt-get update`).

```bash file=install.sh
apt-get install -y curl=7.88.1-10
yum install nginx-1.20.1
apk add curl=8.5.0-r0 jq~1.7
pip install requests==2.31.0 flask~=3.0
pip install "app @ https://x.io/app.tgz" ./dist/app-1.0-py3-none-any.whl
npm install typescript@5.4.5 @scope/pkg@1.2.3
gem install bundler -v 2.5.6
gem install bundler:2.5.6
go install golang.org/x/tools/gopls@v0.15.3
cargo install ripgrep --version 14.1.0
cargo install ripgrep@14.1.0
npm ci
npm install
yarn install
pip install -r requirements.txt
apt-get install ./tool.deb
pip install .
pip install -e .
go install ./cmd/x
cargo install --path .
apt-get install "${pkgs[@]}"
apt-get update
```

```console
$ bashq check --rule unpinned-dependency install.sh
✓ No issues (1 file, 0 functions)
```

## Resources

- [`apt-get(8)`: `install pkg=version`](https://manpages.debian.org/stable/apt/apt-get.8.en.html)
- [pip: Repeatable Installs](https://pip.pypa.io/en/stable/topics/repeatable-installs/)
- [npm: `npm ci`](https://docs.npmjs.com/cli/commands/npm-ci)
