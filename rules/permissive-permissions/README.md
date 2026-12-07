[Documentation](../../docs/README.md) › [Rules](../README.md) › `permissive-permissions`

# permissive-permissions

| Reports | Default |
| --- | --- |
| a file or directory any user can write: chmod 777, umask 000 | on |

## Why is this an issue?

A mode lets any user of the machine write: `chmod 777`, `chmod o+w`,
`mkdir -m 0777`, or `umask 000`, which gives every file the script creates
afterwards to everyone. Another user can then change a script, a
configuration or a log that the script, or root, trusts later.

### Noncompliant code example

```bash
#!/usr/bin/env bash
# Installs the deploy hook.
set -euo pipefail

hook="hooks/deploy.sh"
mkdir -p hooks
cat >"${hook}" <<'EOF'
#!/usr/bin/env bash
echo deploying
EOF

# Every member of the team runs it,
# so let everyone run it.
chmod 777 "${hook}"
```

bashq reports the `chmod`, and the mode shows why: after the script runs,
`hooks/deploy.sh` is `-rwxrwxrwx`, and the last `w` is the write bit of
others, any user. (Another user writing the hook is not shown here: that
would need root to be that user; the mode bits are what the kernel
checks.)

```text
setup.sh:14:1 warning chmod 777 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
```

## How to fix it

Give write to the owner only: `chmod 755` for a directory or a program,
`644` for a file, `600` for a secret. For a shared directory, make a group
and `chmod 2775` it.

### Compliant solution

```bash
#!/usr/bin/env bash
# Installs the deploy hook.
set -euo pipefail

hook="hooks/deploy.sh"
mkdir -p hooks
cat >"${hook}" <<'EOF'
#!/usr/bin/env bash
echo deploying
EOF

# Every member of the team runs it,
# so let everyone run it.
chmod 755 "${hook}"
```

Everyone can still run it; only its owner can change it: the hook is
`-rwxr-xr-x`.

A group shares a directory with `chmod 2775`: the setgid bit gives what is
created in it the directory's group (a directory made in it is
`drwxr-sr-x`, of the same group), and others still cannot write.

## What bashq reports

Octal modes with the write bit of others (`777`, `0666`, `776`), symbolic
clauses that add or set `w` for `o` or `a` (`o+w`, `ugo+rwx`, `u+x,o+w`),
in `chmod`, `install -m` and `mkdir -m`; and `umask` values that do not
mask the write bit of others (`000`, `0`, `001`). Through `sudo` too.

```bash
chmod -R 0666 conf
chmod 776 run.sh
chmod o+w app.log
chmod a=rwx shared
chmod ugo+rwx shared
chmod u+x,o+w run.sh
install -m 777 app /usr/local/bin/app
mkdir -m 0777 /srv/drop
umask 000
umask 0
umask 001
sudo chmod 777 /srv/app
```

`o+w` and `a=rwx` give write to others (`-rw-r--rw-`, `-rwxrwxrwx`);
`umask 000` gives every file and directory created afterwards to everyone
(`-rw-rw-rw-`, `drwxrwxrwx`); `mkdir -m 0777` makes `drwxrwxrwx` whatever
the umask, even `077`. With `umask 022`, the same files are the owner's to
write (`-rw-r--r--`, `drwxr-xr-x`).

## What is not reported

- modes for the owner and the group (`775`, `g+w`, `umask 002`): a
  group-writable directory is often what a team wants;
- a clause with no "who", `chmod +w`, which follows the umask and usually
  leaves others out;
- a sticky directory, `chmod 1777`, the deliberate form of a shared
  directory where users cannot remove each other's files;
- a mode from a variable;
- `chmod 2775`, a directory shared by a group.

```bash
chmod 775 dir
chmod g+w dir
umask 002
chmod +w file
chmod 1777 /srv/drop
chmod "$mode" file
chmod 2775 /srv/team
```

Group modes leave others out: `chmod 775` makes `drwxrwxr-x`, and a file
created under `umask 002` is `-rw-rw-r--`. `chmod +w` follows the umask:
others get write only when the umask lets them (`-rw-r--r--` under
`umask 022`, `-rw-rw-rw-` under `umask 000`). `chmod 1777` sets the sticky
bit, the `t` of `drwxrwxrwt`; that it keeps users from removing each
other's files would need two users to show, and root to be them.

## Resources

- [GNU coreutils: File permissions](https://www.gnu.org/software/coreutils/manual/html_node/File-permissions.html)
- [Bash manual: `umask`](https://www.gnu.org/software/bash/manual/bash.html#index-umask)
