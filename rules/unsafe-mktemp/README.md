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

```bash file=build.sh
#!/usr/bin/env bash
tmp=$(mktemp -u)
echo "writing the token to ${tmp}"
sleep 0.5 # the build
echo "token=s3cret" >"${tmp}"
```

The other process is played by `other.sh`: it learns the name from the
line the script prints, and links it to `victim`, a file of yours. A real
attacker has to guess the name or win a race; what is shown is that
nothing stops it.

```bash file=other.sh
#!/usr/bin/env bash
read -r _ _ _ _ name
ln -s "$PWD/victim" "$name" 2>/dev/null
echo "ln exit status: $?"
```

```console
$ bashq check --rule unsafe-mktemp build.sh
build.sh:2:7 warning mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory) [unsafe-mktemp]

✗ 1 issue: unsafe-mktemp 1 (1 file, 0 functions)
$ export TMPDIR="$PWD/tmp" && mkdir tmp && echo "mine" >victim
$ name=$(mktemp -u)
$ [[ $name == "$TMPDIR"/* ]] && echo "a name in TMPDIR"; [[ -e $name ]] || echo "nothing created"
a name in TMPDIR
nothing created
$ bash build.sh | bash other.sh
ln exit status: 0
$ cat victim
token=s3cret
```

The name was free, the link took it, and the script wrote the token into
`victim`.

## How to fix it

Drop `-u`: `tmp="$(mktemp)"` creates the file, readable by you only, and
`mktemp -d` a directory. When a tool insists on creating the file itself,
give it a name inside a directory made by `mktemp -d`.

### Compliant solution

```bash file=build.sh
#!/usr/bin/env bash
tmp=$(mktemp)
echo "writing the token to ${tmp}"
sleep 0.5 # the build
echo "token=s3cret" >"${tmp}"
```

The file exists before its name is printed: the link is refused, and
`victim` is left alone.

```console
$ bashq check --rule unsafe-mktemp build.sh
✓ No issues (1 file, 0 functions)
$ echo "mine" >victim
$ bash build.sh | bash other.sh
ln exit status: 1
$ cat victim
mine
```

The file is readable by you only, and the directory of `mktemp -d` only you
can enter:

```console
$ stat -c %a "$(mktemp)" "$(mktemp -d)"
600
700
```

## What bashq reports

`mktemp` with `-u`, alone or grouped with other short options (`-du`), or
`--dry-run`, wherever it comes among the options:

```bash file=other.sh
#!/usr/bin/env bash
a=$(mktemp -du)
b=$(mktemp --dry-run)
c=$(mktemp -p /tmp -u)
```

```console
$ bashq check --rule unsafe-mktemp other.sh
other.sh:2:5 warning mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory) [unsafe-mktemp]
other.sh:3:5 warning mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory) [unsafe-mktemp]
other.sh:4:5 warning mktemp -u gives a name, not a file: another process can create it first; drop -u, and let mktemp create the file (or -d a directory) [unsafe-mktemp]

✗ 3 issues: unsafe-mktemp 3 (1 file, 0 functions)
```

## What is not reported

`mktemp` without `-u`, and `mktemp -d`: they create what they name.

## Resources

- [GNU coreutils: `mktemp` invocation](https://www.gnu.org/software/coreutils/manual/html_node/mktemp-invocation.html)
- [CWE-377: Insecure Temporary File](https://cwe.mitre.org/data/definitions/377.html)
