[Documentation](../README.md) › [Rules](README.md) › `relative-path-entry`

# relative-path-entry

| Reports | Default |
| --- | --- |
| PATH has a relative or empty entry | on |

An assignment to `PATH` has an empty entry (`PATH=:/usr/bin`,
`PATH="$PATH:"`, `/usr/bin::/bin`) or a relative one (`.`, `./tools`,
`bin`, a quoted `"~/bin"`, which stays in the value as is: bash expands it
when it looks a command up, but `env`, `xargs`, `sh` and `bash --posix`
read it as a directory named `~` in the current one). The shell then looks
up commands in the current directory: whoever controls that directory can
plant an `ls` or a `git` that the script runs.

```text
env.sh:3:8 warning PATH has the relative entry ./tools: commands are looked up in the current directory; use absolute directories only [relative-path-entry]
```

Every assignment counts: plain, `export`, `local`, `+=`, and the prefix of a
command (`PATH=./bin make`). For `PATH+=:/opt/bin`, the leading colon only
separates the new entry from the old value and is not an empty entry.
Entries that start with an expansion (`$PATH`, `$HOME/bin`, `${dir}`) are not
judged, and an unquoted `~/bin` is the home directory: the shell expands it,
even after a colon. Other variables (`MANPATH`, `CDPATH`) are not checked.

**Fix it.** Use absolute directories: `PATH="${PWD}/tools:${PATH}"`, or
`PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/bin:${PATH}"` for a
directory next to the script.
