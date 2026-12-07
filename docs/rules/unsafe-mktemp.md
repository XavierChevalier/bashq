[Documentation](../README.md) › [Rules](README.md) › `unsafe-mktemp`

# unsafe-mktemp

| Reports | Default |
| --- | --- |
| mktemp -u gives a name, not a file | on |

`mktemp -u` (or `--dry-run`, `-du`…) prints a name that is free now and
creates nothing. Between that and the moment the script creates the file,
another process can create it first, or a link of that name to a file of
yours.

```text
build.sh:8:7 warning mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory) [unsafe-mktemp]
```

**Fix it.** Drop `-u`: `tmp="$(mktemp)"` creates the file, readable by you
only, and `mktemp -d` a directory. When a tool insists on creating the file
itself, give it a name inside a directory made by `mktemp -d`.
