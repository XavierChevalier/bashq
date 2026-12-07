[Documentation](../README.md) › [Rules](README.md) › `unauthenticated-packages`

# unauthenticated-packages

| Reports | Default |
| --- | --- |
| packages installed without checking their signature | on, error |

Packages are installed without checking their signature, so a mirror or a
network in between can serve any package:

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

```text
provision.sh:7:1 error yum --nogpgcheck installs packages without checking their signature: keep the check, and add the repository's key with signed-by [unauthenticated-packages]
```

The severity is `error`. Comments are not read.

**Fix it.** Keep the check, and give the repository its key:
`curl -fsSL "$key_url" | gpg --dearmor -o /etc/apt/keyrings/app.gpg`, then
`deb [signed-by=/etc/apt/keyrings/app.gpg] https://… stable main`.
