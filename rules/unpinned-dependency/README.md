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

```bash
#!/usr/bin/env bash
set -euo pipefail
# Builds the image.
apt-get update
apt-get install -y curl git
```

While the repository holds curl 1.0, the script installs curl 1.0; once
the repository publishes curl 2.0, the same script installs curl 2.0.

## How to fix it

Pin the versions in the script, or move them to a lockfile or a
requirements file the script installs from, and update them on purpose.

### Compliant solution

```bash
#!/usr/bin/env bash
set -euo pipefail
# Builds the image.
apt-get update
apt-get install -y curl=1.0 git=1.0
```

Whatever releases the repository publishes after 1.0, the script installs
curl 1.0 on every run.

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

```bash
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

```text
install.sh:1:1 warning apt installs curl without a version: pin it (curl=<version>), so that every run installs the same code [unpinned-dependency]
install.sh:6:1 warning pip installs requests without a version: pin it (requests==<version>), so that every run installs the same code [unpinned-dependency]
```

The proof runs apt only; bashq's report of the other package managers is
checked, not their behaviour.

## What is not reported

Pinned packages; installs from a lockfile or a requirements file
(`npm ci`, `npm install`, `yarn install`, `pip install -r
requirements.txt`); local packages (`./tool.deb`, `pip install .`,
`pip install -e .`, `go install ./cmd/x`, `cargo install --path .`); a
package list from a variable (`"${pkgs[@]}"`); and other subcommands
(`apt-get update`).

```bash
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

## Resources

- [`apt-get(8)`: `install pkg=version`](https://manpages.debian.org/stable/apt/apt-get.8.en.html)
- [pip: Repeatable Installs](https://pip.pypa.io/en/stable/topics/repeatable-installs/)
- [npm: `npm ci`](https://docs.npmjs.com/cli/commands/npm-ci)
