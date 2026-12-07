[Documentation](../README.md) › [Rules](README.md) › `bash-version`

# bash-version

| Reports | Default |
| --- | --- |
| a feature newer than the bash version targeted | on, target 3.2 |

The code uses a feature newer than the bash version the project targets.
The default target is 3.2, the bash that macOS still ships: a script that
must run there cannot use bash 4.

```text
sync.sh:5:1 warning declare -A (associative array) needs bash 4.0, newer than the 3.2 targeted: macOS still ships bash 3.2; raise rules.bash-version.options.target if you do not support it [bash-version]
```

| Version | Features |
| --- | --- |
| 4.0 | `declare -A` / `local -A` / `typeset -A`, `${v,,}` `${v^^}` `${v,}` `${v^}`, `mapfile` / `readarray`, `\|&`, `&>>`, `;&` and `;;&` in a `case`, `coproc`, `{1..9..2}`, `shopt -s globstar` |
| 4.2 | `[[ -v var ]]`, `declare -g`, a negative length `${v:1:-1}` |
| 4.3 | a negative index `${a[-1]}`, `declare -n` / `local -n`, `wait -n` |
| 4.4 | `${v@Q}` and the other `@` transformations |
| 5.0 | `$EPOCHSECONDS`, `$EPOCHREALTIME`, `$BASH_ARGV0` |
| 5.1 | `$SRANDOM` |

They are read on the syntax tree: the same text in a string or a comment
is not reported. Set the oldest bash you support as `major.minor`:

```yaml
rules:
  bash-version:
    options: {target: "4.4"}
```

A target bashq cannot read (`latest`) turns the rule off.

**Fix it.** Use the older form (`tr '[:upper:]' '[:lower:]'` for `${v,,}`,
a `while read` loop for `mapfile`, `"${a[${#a[@]}-1]}"` for `${a[-1]}`), or
raise the target.
