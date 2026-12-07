[Documentation](../README.md) › [Rules](README.md) › `unpinned-dependency`

# unpinned-dependency

| Reports | Default |
| --- | --- |
| a package installed without a version | on |

A package is installed without a version. The same script installs
different code from one run to the next, a build that passed yesterday
breaks today, and a compromised release gets in unnoticed.

```text
build-image.sh:5:1 warning apt-get installs curl, git without a version: pin it (curl=<version>), so that every run installs the same code [unpinned-dependency]
```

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

Not reported: installs from a lockfile or a requirements file (`npm ci`,
`npm install`, `yarn install`, `pip install -r requirements.txt`), local
packages (`./tool.deb`, `pip install .`, `pip install -e .`,
`go install ./cmd/x`, `cargo install --path .`), a package list from a
variable (`"${pkgs[@]}"`), and other subcommands (`apt-get update`).

**Fix it.** Pin the versions in the script, or move them to a lockfile or a
requirements file the script installs from, and update them on purpose.
