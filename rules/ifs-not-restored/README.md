[Documentation](../../docs/README.md) › [Rules](../README.md) › `ifs-not-restored`

# ifs-not-restored

| Reports | Default |
| --- | --- |
| IFS is changed for the whole script | on |

## Why is this an issue?

`IFS` says where bash splits the words of an unquoted expansion and the
fields of `read`. A function that sets `IFS=,` to read one CSV line, with no
`local` and no restore, changes it for the rest of the script: every later
`for w in $list` and every `read` of its callers splits on commas, and no
longer on spaces.

### Noncompliant code example

`import.sh`:

```bash
#!/usr/bin/env bash
list="a b,c"
parse() {
  local line=$1
  echo "parse ${line}"
  IFS=,
  read -r first rest <<<"${line}"
  echo "first=${first}"
}
parse "x,y z"
for w in $list; do echo "[${w}]"; done
read -r one two <<<"1 2"
echo "one=${one}"
```

```text
import.sh:6:3 warning IFS is changed for everything that follows: use local IFS, a prefix (IFS=, read …), or restore it [ifs-not-restored]
```

`parse` reads `x` as the first field, as meant. But after it, the loop
splits `a b,c` on the comma, not on the space, into `a b` and `c`, and
`read` puts `1 2` whole in `one`.

## How to fix it

`local IFS=,` in a function: the change ends with it. Or a prefix,
`IFS=, read -r a b`, which lasts one command. Or save the old value and
restore it.

### Compliant solution

```bash
#!/usr/bin/env bash
list="a b,c"
parse() {
  local line=$1
  echo "parse ${line}"
  local IFS=,
  read -r first rest <<<"${line}"
  echo "first=${first}"
}
parse "x,y z"
for w in $list; do echo "[${w}]"; done
read -r one two <<<"1 2"
echo "one=${one}"
```

`parse` still reads `x`, and the rest of the script splits on the space
again: the loop prints `a` and `b,c`, and `one` gets `1`.

## What bashq reports

An assignment to `IFS` that lasts for the rest of the script, or for the
callers of a function: at the top level, or in a function without
`local IFS`, with no restore after it in the same scope. A restore is an
assignment of a saved value (`IFS=$old_ifs`), of the default
(`IFS=$' \t\n'`), or `unset IFS`, after the change.

Each of the three restores brings back the default splitting, on space, tab
and newline: after it, `a b`, a tab and `c,d` split into three words,
`a`, `b` and `c,d`.

## What is not reported

- a prefix assignment (`IFS=, read -r a b`), which lasts one command;
- a change in a subshell;
- a change followed by a restore;
- the strict mode's `IFS=$'\n\t'` at the top level, set for the whole
  script on purpose.

```bash
#!/usr/bin/env bash
list="a b,c"
IFS=, read -r first rest <<<"x,y z"
( IFS=,; echo "${first}" )
old_ifs=$IFS
IFS=,
read -r a b <<<"1,2"
IFS=$old_ifs
IFS=:
IFS=$' \t\n'
IFS=';'
unset IFS
for w in $list; do echo "[${w}]"; done
```

```bash
#!/usr/bin/env bash
set -euo pipefail
IFS=$'\n\t'
```

None of these is reported. The first script prints `x`, then `[a]` and
`[b,c]`: the loop at its end splits on the space again.

A prefix leaves `IFS` as it was: after `IFS=, read -r a b <<<"1,2"`, `a`
is `1` and `IFS` is still `$' \t\n'`.

## Resources

- [Bash manual: Word Splitting](https://www.gnu.org/software/bash/manual/bash.html#Word-Splitting)
- [Bash manual: Bash Variables (`IFS`)](https://www.gnu.org/software/bash/manual/bash.html#index-IFS)
- [BashFAQ/001: How can I read a file line-by-line?](https://mywiki.wooledge.org/BashFAQ/001):
  `IFS=` as a prefix of `read`.
