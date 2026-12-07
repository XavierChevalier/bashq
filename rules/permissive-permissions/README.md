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

```bash file=setup.sh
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

bashq reports the `chmod`, and the mode shows why: the last `w` is the
write bit of others, any user.

```console
$ umask 022
$ bashq check --rule permissive-permissions setup.sh
setup.sh:14:1 warning chmod 777 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]

✗ 1 issue: permissive-permissions 1 (1 file, 0 functions)
$ bash setup.sh && stat -c %A hooks/deploy.sh
-rwxrwxrwx
```

Showing another user write the hook would need root to be that user; the
mode bits are what the kernel checks.

## How to fix it

Give write to the owner only: `chmod 755` for a directory or a program,
`644` for a file, `600` for a secret. For a shared directory, make a group
and `chmod 2775` it.

### Compliant solution

```bash file=setup.sh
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

Everyone can still run it; only its owner can change it:

```console
$ bashq check --rule permissive-permissions setup.sh
✓ No issues (1 file, 0 functions)
$ bash setup.sh && stat -c %A hooks/deploy.sh
-rwxr-xr-x
```

A group shares a directory with `chmod 2775`: the setgid bit gives what is
created in it the directory's group, and others still cannot write.

```console
$ mkdir team && chmod 2775 team && mkdir team/sub
$ stat -c %A team team/sub
drwxrwsr-x
drwxr-sr-x
$ [[ "$(stat -c %G team/sub)" == "$(stat -c %G team)" ]] && echo "same group"
same group
```

## What bashq reports

Octal modes with the write bit of others (`777`, `0666`, `776`), symbolic
clauses that add or set `w` for `o` or `a` (`o+w`, `ugo+rwx`, `u+x,o+w`),
in `chmod`, `install -m` and `mkdir -m`; and `umask` values that do not
mask the write bit of others (`000`, `0`, `001`). Through `sudo` too.

```bash file=forms.sh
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

```console
$ bashq check --rule permissive-permissions forms.sh
forms.sh:1:1 warning chmod 0666 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:2:1 warning chmod 776 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:3:1 warning chmod o+w lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:4:1 warning chmod a=rwx lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:5:1 warning chmod ugo+rwx lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:6:1 warning chmod u+x,o+w lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:7:1 warning install -m 777 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:8:1 warning mkdir -m 0777 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
forms.sh:9:1 warning umask 000 lets any user write the files the script creates: use umask 022, or 077 for private files [permissive-permissions]
forms.sh:10:1 warning umask 0 lets any user write the files the script creates: use umask 022, or 077 for private files [permissive-permissions]
forms.sh:11:1 warning umask 001 lets any user write the files the script creates: use umask 022, or 077 for private files [permissive-permissions]
forms.sh:12:1 warning chmod 777 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]

✗ 12 issues: permissive-permissions 12 (1 file, 0 functions)
```

`o+w` and `a=rwx` give write to others; `umask 000` gives every file and
directory created afterwards to everyone; `mkdir -m 0777` does whatever the
umask:

```console
$ : >app.log && chmod 644 app.log && chmod o+w app.log && stat -c %A app.log
-rw-r--rw-
$ chmod a=rwx app.log && stat -c %A app.log
-rwxrwxrwx
$ bash -c 'umask 000; echo "port=80" >app.conf; mkdir cache' && stat -c %A app.conf cache
-rw-rw-rw-
drwxrwxrwx
$ bash -c 'umask 077; mkdir -m 0777 drop' && stat -c %A drop
drwxrwxrwx
```

With `umask 022`, the same files are the owner's to write:

```console
$ rm -r app.conf cache && bash -c 'umask 022; echo "port=80" >app.conf; mkdir cache' && stat -c %A app.conf cache
-rw-r--r--
drwxr-xr-x
```

## What is not reported

- modes for the owner and the group (`775`, `g+w`, `umask 002`): a
  group-writable directory is often what a team wants;
- a clause with no "who", `chmod +w`, which follows the umask and usually
  leaves others out;
- a sticky directory, `chmod 1777`, the deliberate form of a shared
  directory where users cannot remove each other's files;
- a mode from a variable;
- `chmod 2775`, a directory shared by a group.

```bash file=silent.sh
chmod 775 dir
chmod g+w dir
umask 002
chmod +w file
chmod 1777 /srv/drop
chmod "$mode" file
chmod 2775 /srv/team
```

```console
$ bashq check --rule permissive-permissions silent.sh
✓ No issues (1 file, 0 functions)
```

Group modes leave others out:

```console
$ mkdir shared && chmod 775 shared && stat -c %A shared
drwxrwxr-x
$ bash -c 'umask 002; : >shared/notes' && stat -c %A shared/notes
-rw-rw-r--
```

`chmod +w` follows the umask: others get write only when the umask lets
them.

```console
$ : >file && chmod 444 file && bash -c 'umask 022; chmod +w file' && stat -c %A file
-rw-r--r--
$ chmod 444 file && bash -c 'umask 000; chmod +w file' && stat -c %A file
-rw-rw-rw-
```

`chmod 1777` sets the sticky bit, the `t`; that it keeps users from
removing each other's files would need two users to show, and root to be
them:

```console
$ mkdir sticky && chmod 1777 sticky && stat -c %A sticky
drwxrwxrwt
```

## Resources

- [GNU coreutils: File permissions](https://www.gnu.org/software/coreutils/manual/html_node/File-permissions.html)
- [Bash manual: `umask`](https://www.gnu.org/software/bash/manual/bash.html#index-umask)
