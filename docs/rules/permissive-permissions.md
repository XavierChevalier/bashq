[Documentation](../README.md) › [Rules](README.md) › `permissive-permissions`

# permissive-permissions

| Reports | Default |
| --- | --- |
| a file or directory any user can write: chmod 777, umask 000 | on |

A mode lets any user write: `chmod 777`, `chmod -R 0666`, `chmod o+w`,
`chmod a=rwx`, `install -m 777`, `mkdir -m 0777`, or `umask 000`, which
gives every file the script creates afterwards to everyone. Another user
can then change a script, a configuration or a log that the script, or
root, trusts later.

```text
setup.sh:14:1 warning chmod 777 lets any user write: give write to the owner only (755, 644, u+w) [permissive-permissions]
```

Reported: octal modes with the write bit of others (`777`, `0666`, `776`),
symbolic clauses that add or set `w` for `o` or `a` (`o+w`, `ugo+rwx`,
`u+x,o+w`), and `umask` values that do not mask the write bit of others
(`000`, `0`, `001`). Through `sudo` too.

Not reported: modes for the owner and the group (`775`, `g+w`, `umask 002`:
a group-writable directory is often what a team wants); a clause with no
"who", `chmod +w`, which follows the umask and usually leaves others out;
a sticky directory, `chmod 1777`, the deliberate form of a shared directory
where users cannot remove each other's files; a mode from a variable.

**Fix it.** Give write to the owner only: `chmod 755` for a directory or a
program, `644` for a file, `600` for a secret. For a shared directory, make
a group and `chmod 2775` it.
