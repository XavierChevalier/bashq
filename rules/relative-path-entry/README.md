[Documentation](../../docs/README.md) › [Rules](../README.md) › `relative-path-entry`

# relative-path-entry

| Reports | Default |
| --- | --- |
| PATH has a relative or empty entry | on |

## Why is this an issue?

An assignment to `PATH` has an empty entry (`PATH=:/usr/bin`,
`PATH="$PATH:"`, `/usr/bin::/bin`) or a relative one (`.`, `./tools`,
`bin`). The shell then looks up commands in the current directory, not in
the script's: whoever controls the directory the script is run from can
plant a `deploy`, an `ls` or a `git` that the script runs.

### Noncompliant code example

The project keeps its deploy tool next to the script, in
`project/tools/`. Someone left a `tools/deploy` of their own in
`elsewhere/`, and an executable `hello`:

<!--
```bash file=project/tools/deploy mode=755
#!/bin/sh
echo "the project's deploy"
```

```bash file=elsewhere/tools/deploy mode=755
#!/bin/sh
echo "planted"
```

```bash file=elsewhere/hello mode=755
#!/bin/sh
echo "planted"
```
-->

```bash file=project/env.sh
#!/usr/bin/env bash
# Runs the deploy tool of the project.
export PATH="./tools:${PATH}"
deploy
```

Run from `elsewhere/`, the script runs the planted tool:

```console
$ bashq check --rule relative-path-entry project/env.sh
project/env.sh:3:8 warning PATH has the relative entry ./tools: commands are looked up in the current directory; use absolute directories only [relative-path-entry]

✗ 1 issue: relative-path-entry 1 (1 file, 0 functions)
$ (cd elsewhere && bash ../project/env.sh)
planted
```

An empty entry, first, last or in the middle, is the current directory
too; without it, `hello` is not found:

```console
$ cd elsewhere
$ for path in :/usr/bin:/bin /usr/bin:/bin: /usr/bin::/bin; do
>   echo "PATH=$path: $(env PATH="$path" /bin/bash -c hello)"
> done
PATH=:/usr/bin:/bin: planted
PATH=/usr/bin:/bin:: planted
PATH=/usr/bin::/bin: planted
$ env PATH=/usr/bin:/bin /bin/bash -c hello 2>/dev/null; echo "exit status: $?"
exit status: 127
$ cd ..
```

## How to fix it

Use absolute directories: `PATH="${PWD}/tools:${PATH}"`, or anchor the
directory to the script,
`PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/tools:${PATH}"`.

### Compliant solution

```bash file=project/env.sh
#!/usr/bin/env bash
# Runs the deploy tool of the project.
export PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/tools:${PATH}"
deploy
```

```console
$ bashq check --rule relative-path-entry project/env.sh
✓ No issues (1 file, 0 functions)
$ (cd elsewhere && bash ../project/env.sh; echo "exit status: $?")
the project's deploy
exit status: 0
```

## What bashq reports

Every assignment counts: plain, `export`, `local`, `+=`, and the prefix of a
command (`PATH=./bin make`). A quoted `"~/bin"` is a relative entry too.

```bash file=paths.sh
PATH=:/usr/bin
PATH="$PATH:"
PATH=/usr/bin::/bin
PATH="~/bin:$PATH"
f() { local PATH=bin; }
PATH+=:.
PATH=./bin make
```

```console
$ bashq check --rule relative-path-entry paths.sh
paths.sh:1:1 warning PATH has an empty entry: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
paths.sh:2:1 warning PATH has an empty entry: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
paths.sh:3:1 warning PATH has an empty entry: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
paths.sh:4:1 warning PATH has the relative entry ~/bin: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
paths.sh:5:13 warning PATH has the relative entry bin: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
paths.sh:6:1 warning PATH has the relative entry .: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
paths.sh:7:1 warning PATH has the relative entry ./bin: commands are looked up in the current directory; use absolute directories only [relative-path-entry]

✗ 7 issues: relative-path-entry 7 (1 file, 1 function)
```

A quoted tilde is not expanded: it stays in the value as is.

```console
$ HOME=/home/someone bash -c 'PATH="~/bin:/usr/bin:/bin"; echo "$PATH"'
~/bin:/usr/bin:/bin
```

bash expands it when it looks a command up, but `env`, `xargs`, `sh` and
`bash --posix` read it as a directory named `~` in the current one:

<!--
```bash file=elsewhere/~/bin/hello mode=755
#!/bin/sh
echo "planted under a directory named ~"
```

```bash file=elsewhere/home/bin/hello mode=755
#!/bin/sh
echo "the home's hello"
```
-->

```console
$ cd elsewhere
$ for run in hello 'env hello' 'xargs hello </dev/null' 'sh -c hello' 'bash --posix -c hello'; do
>   echo "$run: $(HOME="$PWD/home" /bin/bash -c "PATH='~/bin:/usr/bin:/bin'; $run")"
> done
hello: the home's hello
env hello: planted under a directory named ~
xargs hello </dev/null: planted under a directory named ~
sh -c hello: planted under a directory named ~
bash --posix -c hello: planted under a directory named ~
$ cd ..
```

## What is not reported

- `PATH+=:/opt/bin`: the leading colon of an append only separates the new
  entry from the old value, it is not an empty entry;
- an unquoted `~/bin`, even after a colon: the shell expands it to the home
  directory;
- entries that start with an expansion (`$PATH`, `$HOME/bin`, `${dir}`),
  which are not judged;
- other variables (`MANPATH`, `CDPATH`).

```bash file=paths.sh
PATH+=:/opt/bin
PATH=~/bin:/usr/bin
PATH=/usr/bin:~/bin
PATH="$HOME/bin:$PATH"
MANPATH=.:/usr/share/man
```

```console
$ bashq check --rule relative-path-entry paths.sh
✓ No issues (1 file, 0 functions)
$ bash -c 'PATH=/usr/bin; PATH+=:/opt/bin; echo "$PATH"'
/usr/bin:/opt/bin
$ HOME=/home/someone bash -c 'PATH=/usr/bin:~/bin; echo "$PATH"'
/usr/bin:/home/someone/bin
```

## Resources

- [Bash manual: Tilde Expansion](https://www.gnu.org/software/bash/manual/bash.html#Tilde-Expansion)
- [Bash manual: Bourne Shell Variables, `PATH`](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Variables):
  "A zero-length (null) directory name in the value of PATH indicates the
  current directory."
- [POSIX: Environment Variables, `PATH`](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap08.html)
