[Documentation](../README.md) › [Rules](README.md) › `substitution-depth`

# substitution-depth

| Reports | Default |
| --- | --- |
| command substitutions nested too deep | on, max 2 |

Command and process substitutions nest deeper than the max (default 2):
`$(dirname $(cd $(dirname "$1") && pwd))` is 3 deep. Backticks count like
`$( … )`. The finding is on the outermost substitution, with the depth of
its deepest branch; substitutions side by side do not add up.

```text
setup.sh:18:12 warning command substitutions nested 3 deep: give the inner results a name (max 2) [substitution-depth]
```

**Fix it.** Give the inner results a name, one per line:

```bash
dir="$(dirname "$1")"
dir="$(cd "${dir}" && pwd -P)"
root="$(dirname "${dir}")"
```
