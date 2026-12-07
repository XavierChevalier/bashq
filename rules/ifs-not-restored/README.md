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

```bash file=import.sh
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

```console
$ bashq check --rule ifs-not-restored import.sh
import.sh:6:3 warning IFS is changed for everything that follows: use local IFS, a prefix (IFS=, read …), or restore it [ifs-not-restored]

✗ 1 issue: ifs-not-restored 1 (1 file, 1 function)
$ bash import.sh
parse x,y z
first=x
[a b]
[c]
one=1 2
```

After `parse`, the loop splits `a b,c` on the comma, not on the space, and
`read` puts `1 2` whole in `one`.

## How to fix it

`local IFS=,` in a function: the change ends with it. Or a prefix,
`IFS=, read -r a b`, which lasts one command. Or save the old value and
restore it.

### Compliant solution

```bash file=import.sh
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

```console
$ bashq check --rule ifs-not-restored import.sh
✓ No issues (1 file, 1 function)
$ bash import.sh
parse x,y z
first=x
[a]
[b,c]
one=1
```

## What bashq reports

An assignment to `IFS` that lasts for the rest of the script, or for the
callers of a function: at the top level, or in a function without
`local IFS`, with no restore after it in the same scope. A restore is an
assignment of a saved value (`IFS=$old_ifs`), of the default
(`IFS=$' \t\n'`), or `unset IFS`, after the change.

Each of the three restores brings back the default splitting, on space, tab
and newline, here into three words:

```console
$ bash -c 'old_ifs=$IFS; IFS=,; IFS=$old_ifs; set -- $1; echo "$#"' _ $'a b\tc,d'
3
$ bash -c 'IFS=,; IFS=$'"'"' \t\n'"'"'; set -- $1; echo "$#"' _ $'a b\tc,d'
3
$ bash -c 'IFS=,; unset IFS; set -- $1; echo "$#"' _ $'a b\tc,d'
3
```

## What is not reported

- a prefix assignment (`IFS=, read -r a b`), which lasts one command;
- a change in a subshell;
- a change followed by a restore;
- the strict mode's `IFS=$'\n\t'` at the top level, set for the whole
  script on purpose.

```bash file=kept.sh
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

```bash file=strict.sh
#!/usr/bin/env bash
set -euo pipefail
IFS=$'\n\t'
```

```console
$ bashq check --rule ifs-not-restored kept.sh strict.sh
✓ No issues (2 files, 0 functions)
$ bash kept.sh
x
[a]
[b,c]
```

The loop at the end of `kept.sh` splits on the space again. A prefix leaves
`IFS` as it was:

```console
$ bash -c 'IFS=, read -r a b <<<"1,2"; echo "$a"; printf "%q\n" "$IFS"'
1
$' \t\n'
```

## Resources

- [Bash manual: Word Splitting](https://www.gnu.org/software/bash/manual/bash.html#Word-Splitting)
- [Bash manual: Bash Variables (`IFS`)](https://www.gnu.org/software/bash/manual/bash.html#index-IFS)
- [BashFAQ/001: How can I read a file line-by-line?](https://mywiki.wooledge.org/BashFAQ/001):
  `IFS=` as a prefix of `read`.
