[Documentation](../../docs/README.md) › [Rules](../README.md) › `unsafe-mktemp`

# unsafe-mktemp

| Reports | Default |
| --- | --- |
| mktemp -u gives a name, not a file | on |

## Why is this an issue?

`mktemp -u` (or `--dry-run`, `-du`…) prints a name that is free now and
creates nothing. Between that and the moment the script creates the file,
another process can create it first, or a link of that name to a file of
yours: the script then writes through the link, into your file.

### Noncompliant code example

The script writes a token to a temporary file, after the build:

```bash
#!/usr/bin/env bash
tmp=$(mktemp -u)
echo "writing the token to ${tmp}"
sleep 0.5 # the build
echo "token=s3cret" >"${tmp}"
```

The name is free and nothing exists under it, so any process that learns
it (here from the line the script prints) can link it to a file of yours
before the script writes: `ln -s ~/victim "$name"` succeeds, and the token
lands in `victim`. A real attacker has to guess the name or win a race;
nothing in the script stops it.

## How to fix it

Drop `-u`: `tmp="$(mktemp)"` creates the file, readable by you only, and
`mktemp -d` a directory. When a tool insists on creating the file itself,
give it a name inside a directory made by `mktemp -d`.

### Compliant solution

```bash
#!/usr/bin/env bash
tmp=$(mktemp)
echo "writing the token to ${tmp}"
sleep 0.5 # the build
echo "token=s3cret" >"${tmp}"
```

The file exists before its name is printed: a link of that name is
refused, and `victim` is left alone. The file is readable by you only
(mode 600), and the directory of `mktemp -d` only you can enter (mode 700).

## What bashq reports

`mktemp` with `-u`, alone or grouped with other short options (`-du`), or
`--dry-run`, wherever it comes among the options:

```bash
#!/usr/bin/env bash
a=$(mktemp -du)
b=$(mktemp --dry-run)
c=$(mktemp -p /tmp -u)
```

```text
other.sh:2:5 warning mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory) [unsafe-mktemp]
```

## What is not reported

`mktemp` without `-u`, and `mktemp -d`: they create what they name.

## Resources

- [GNU coreutils: `mktemp` invocation](https://www.gnu.org/software/coreutils/manual/html_node/mktemp-invocation.html)
- [CWE-377: Insecure Temporary File](https://cwe.mitre.org/data/definitions/377.html)
