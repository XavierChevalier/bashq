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
`project/tools/`; the script is `project/env.sh`:

```bash
#!/usr/bin/env bash
# Runs the deploy tool of the project.
export PATH="./tools:${PATH}"
deploy
```

Run from another directory where someone left a `tools/deploy` of their
own, the script runs that planted tool, not the project's.

An empty entry, first, last or in the middle (`:/usr/bin:/bin`,
`/usr/bin:/bin:`, `/usr/bin::/bin`), is the current directory too: a
`hello` planted there is run, where with `PATH=/usr/bin:/bin` it is not
found (exit status 127).

## How to fix it

Use absolute directories: `PATH="${PWD}/tools:${PATH}"`, or anchor the
directory to the script,
`PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/tools:${PATH}"`.

### Compliant solution

```bash
#!/usr/bin/env bash
# Runs the deploy tool of the project.
export PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/tools:${PATH}"
deploy
```

From whatever directory it is run, the script runs the project's deploy.

## What bashq reports

Every assignment counts: plain, `export`, `local`, `+=`, and the prefix of a
command (`PATH=./bin make`). A quoted `"~/bin"` is a relative entry too.

```bash
PATH=:/usr/bin
PATH="$PATH:"
PATH=/usr/bin::/bin
PATH="~/bin:$PATH"
f() { local PATH=bin; }
PATH+=:.
PATH=./bin make
```

```text
paths.sh:1:1 warning PATH has an empty entry: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
paths.sh:4:1 warning PATH has the relative entry ~/bin: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
```

A quoted tilde is not expanded: it stays in the value as is, `~/bin`. bash
expands it when it looks a command up, but `env`, `xargs`, `sh` and
`bash --posix` read it as a directory named `~` in the current one, and run
what is planted there.

## What is not reported

- `PATH+=:/opt/bin`: the leading colon of an append only separates the new
  entry from the old value (`/usr/bin` becomes `/usr/bin:/opt/bin`), it is
  not an empty entry;
- an unquoted `~/bin`, even after a colon: the shell expands it to the home
  directory (`PATH=/usr/bin:~/bin` holds `/usr/bin:/home/someone/bin`);
- entries that start with an expansion (`$PATH`, `$HOME/bin`, `${dir}`),
  which are not judged;
- other variables (`MANPATH`, `CDPATH`).

```bash
PATH+=:/opt/bin
PATH=~/bin:/usr/bin
PATH=/usr/bin:~/bin
PATH="$HOME/bin:$PATH"
MANPATH=.:/usr/share/man
```

## Resources

- [Bash manual: Tilde Expansion](https://www.gnu.org/software/bash/manual/bash.html#Tilde-Expansion)
- [Bash manual: Bourne Shell Variables, `PATH`](https://www.gnu.org/software/bash/manual/bash.html#Bourne-Shell-Variables):
  "A zero-length (null) directory name in the value of PATH indicates the
  current directory."
- [POSIX: Environment Variables, `PATH`](https://pubs.opengroup.org/onlinepubs/9699919799/basedefs/V1_chap08.html)
